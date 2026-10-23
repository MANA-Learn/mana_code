// Package instance hands explicit launch requests to the process which owns
// a state directory. Kernel locks, not PID files, establish ownership.
package instance

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mana/internal/physicalpath"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Request struct {
	Paths    []string  `json:"paths,omitempty"`
	Position *Position `json:"position,omitempty"`
}
type Position struct {
	Path         string
	Line, Column int
}
type endpoint struct {
	Address, Token string
	Version        int
}
type envelope struct {
	Token   string
	Request Request
}
type response struct{ Error string }
type Server struct {
	Requests chan Request
	Done     chan struct{}
	listener net.Listener
	lock     *os.File
	root     string
	endpoint endpoint
	once     sync.Once
}

// Acquire returns an owner, or forwards to the existing owner and returns
// forwarded=true. Failure never authorizes a second writer for the state.
func Acquire(root string, request Request) (owner *Server, forwarded bool, err error) {
	if err = validRequest(request); err != nil {
		return nil, false, err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return nil, false, err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return nil, false, err
	}
	root, err = physicalpath.Resolve(root)
	if err != nil {
		return nil, false, err
	}
	lockPath := filepath.Join(root, "launch.lock")
	if info, e := os.Lstat(lockPath); e == nil && !info.Mode().IsRegular() {
		return nil, false, errors.New("launch lock must be a regular file")
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, false, err
	}
	locked, err := tryLock(lock)
	if err != nil {
		lock.Close()
		return nil, false, err
	}
	if !locked {
		lock.Close()
		deadline := time.Now().Add(3 * time.Second)
		for {
			var ep endpoint
			data, e := os.ReadFile(filepath.Join(root, "launch.json"))
			if e == nil {
				e = json.Unmarshal(data, &ep)
			}
			if e == nil {
				e = send(ep, request)
			}
			if e == nil {
				return nil, true, nil
			}
			if time.Now().After(deadline) {
				return nil, false, fmt.Errorf("existing MANA process did not accept launch: %w", e)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	defer func() {
		if err != nil {
			lock.Close()
		}
	}()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, false, err
	}
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		listener.Close()
		return nil, false, err
	}
	ep := endpoint{listener.Addr().String(), hex.EncodeToString(secret), 1}
	data, _ := json.Marshal(ep)
	// Only the lock owner writes/removes this endpoint. Clients tolerate a
	// partial startup write; no stale PID ever permits another state writer.
	if err = writeEndpoint(root, data); err != nil {
		listener.Close()
		return nil, false, err
	}
	s := &Server{Requests: make(chan Request, 32), Done: make(chan struct{}), listener: listener, lock: lock, root: root, endpoint: ep}
	go s.serve()
	return s, false, nil
}

func writeEndpoint(root string, data []byte) error {
	f, err := os.CreateTemp(root, ".launch-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = privateEndpoint(f); err != nil {
		f.Close()
		return err
	}
	_, err = f.Write(data)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(root, "launch.json"))
}

func validRequest(r Request) error {
	if r.Position != nil && (!slices.Contains(r.Paths, r.Position.Path) || r.Position.Line < 1 || r.Position.Column < 1) {
		return errors.New("invalid launch position")
	}
	if len(r.Paths) > 128 {
		return errors.New("too many launch paths")
	}
	for _, p := range r.Paths {
		if !filepath.IsAbs(p) || len(p) > 8192 {
			return errors.New("launch paths must be absolute local paths")
		}
	}
	return nil
}
func send(ep endpoint, r Request) error {
	if ep.Version != 1 || len(ep.Token) != 64 {
		return errors.New("invalid launch endpoint")
	}
	host, _, err := net.SplitHostPort(ep.Address)
	if err != nil || host != "127.0.0.1" {
		return errors.New("launch endpoint is not loopback")
	}
	if err = validRequest(r); err != nil {
		return err
	}
	c, err := net.DialTimeout("tcp4", ep.Address, time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	if err = json.NewEncoder(c).Encode(envelope{ep.Token, r}); err != nil {
		return err
	}
	var reply response
	if err = json.NewDecoder(io.LimitReader(c, 4096)).Decode(&reply); err != nil {
		return err
	}
	if reply.Error != "" {
		return errors.New(reply.Error)
	}
	return nil
}
func (s *Server) serve() {
	slots := make(chan struct{}, 16)
	for {
		c, err := s.listener.Accept()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			go func() { defer func() { <-slots }(); s.receive(c) }()
		default:
			c.Close()
		}
	}
}
func (s *Server) receive(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(2 * time.Second))
	var env envelope
	if err := json.NewDecoder(io.LimitReader(c, 1<<20)).Decode(&env); err != nil {
		return
	}
	reply := response{}
	if subtle.ConstantTimeCompare([]byte(env.Token), []byte(s.endpoint.Token)) != 1 {
		reply.Error = "launch authentication failed"
	} else if err := validRequest(env.Request); err != nil {
		reply.Error = err.Error()
	} else {
		select {
		case <-s.Done:
			reply.Error = "MANA is closing"
		case s.Requests <- env.Request:
		default:
			reply.Error = "MANA launch queue is full"
		}
	}
	json.NewEncoder(c).Encode(reply)
}
func (s *Server) Close() {
	s.once.Do(func() {
		close(s.Done)
		s.listener.Close()
		if data, err := os.ReadFile(filepath.Join(s.root, "launch.json")); err == nil {
			var ep endpoint
			if json.Unmarshal(data, &ep) == nil && ep.Token == s.endpoint.Token {
				os.Remove(filepath.Join(s.root, "launch.json"))
			}
		}
		s.lock.Close()
	})
}
