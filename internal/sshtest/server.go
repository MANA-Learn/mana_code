// Package sshtest provides an ephemeral loopback SSH host for integration tests.
// It is never imported by the application binary. Windows uses Git Bash as
// the POSIX test host; clients still run the real system OpenSSH executable.
package sshtest

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"io"
	"mana/internal/mayoi/remote"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type Host struct {
	Conn   *remote.Conn
	Dir    string
	closed chan struct{}
	stop   func()
}

func Start(t *testing.T) *Host {
	t.Helper()
	if _, e := exec.LookPath("ssh"); e != nil {
		t.Skip("system OpenSSH unavailable")
	}
	shell := "/bin/sh"
	if runtime.GOOS == "windows" {
		git, _ := exec.LookPath("git")
		shell = filepath.Join(filepath.Dir(filepath.Dir(git)), "bin/bash.exe")
		if _, e := os.Stat(shell); e != nil {
			t.Skip("Git Bash required for Windows POSIX host tests")
		}
	}
	home := t.TempDir()
	remoteHome := filepath.ToSlash(home)
	if runtime.GOOS == "windows" {
		remoteHome = posix(home)
		os.MkdirAll(filepath.Join(home, "test-bin"), 0700)
		git, _ := exec.LookPath("git")
		wrapper := "#!/bin/bash\n'" + posix(git) + "' \"$@\" | sed -E 's#([A-Za-z]):/#/\\L\\1/#g'\nexit ${PIPESTATUS[0]}\n"
		os.WriteFile(filepath.Join(home, "test-bin", "git"), []byte(wrapper), 0700)
		os.WriteFile(filepath.Join(home, "test-bin", "uname"), []byte("#!/bin/sh\nprintf 'Linux\\n'\n"), 0700)
	}
	_, hostkey, _ := ed25519.GenerateKey(rand.Reader)
	_, clientkey, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(hostkey)
	clientSigner, _ := ssh.NewSignerFromKey(clientkey)
	keyblock, e := ssh.MarshalPrivateKey(clientkey, "")
	if e != nil {
		t.Fatal(e)
	}
	identity := filepath.Join(home, "identity")
	if e = os.WriteFile(identity, pem.EncodeToMemory(keyblock), 0600); e != nil {
		t.Fatal(e)
	}
	if e = secureKey(identity); e != nil {
		t.Fatal(e)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	config := &ssh.ServerConfig{PublicKeyCallback: func(meta ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if meta.User() == "mana-test" && bytes.Equal(key.Marshal(), clientSigner.PublicKey().Marshal()) {
			return nil, nil
		}
		return nil, fmt.Errorf("unknown test identity")
	}}
	config.AddHostKey(signer)
	known := filepath.Join(home, "known_hosts")
	os.WriteFile(known, []byte(knownhosts.Line([]string{listener.Addr().String()}, signer.PublicKey())+"\n"), 0600)
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	alias := "mana-loop-" + port
	cfg := filepath.Join(home, "config")
	cfgtext := fmt.Sprintf("Host %s\n HostName 127.0.0.1\n Port %s\n User mana-test\n IdentityFile \"%s\"\n IdentitiesOnly yes\n UserKnownHostsFile \"%s\"\n StrictHostKeyChecking yes\n", alias, port, filepath.ToSlash(identity), filepath.ToSlash(known))
	os.WriteFile(cfg, []byte(cfgtext), 0600)
	ctx, cancel := context.WithCancel(context.Background())
	var mu sync.Mutex
	var clients []net.Conn
	var wg sync.WaitGroup
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			socket, e := listener.Accept()
			if e != nil {
				return
			}
			mu.Lock()
			clients = append(clients, socket)
			mu.Unlock()
			wg.Go(func() {
				defer socket.Close()
				conn, channels, reqs, e := ssh.NewServerConn(socket, config)
				if e != nil {
					return
				}
				defer conn.Close()
				go ssh.DiscardRequests(reqs)
				childCtx, childCancel := context.WithCancel(ctx)
				defer childCancel()
				go func() { conn.Wait(); childCancel() }()
				for newChannel := range channels {
					if newChannel.ChannelType() == "direct-tcpip" {
						forwardTestChannel(childCtx, newChannel, &wg)
						continue
					}
					if newChannel.ChannelType() != "session" {
						newChannel.Reject(ssh.UnknownChannelType, "test sessions only")
						continue
					}
					ch, requests, e := newChannel.Accept()
					if e != nil {
						continue
					}
					wg.Go(func() {
						defer ch.Close()
						for req := range requests {
							switch req.Type {
							case "pty-req", "env":
								req.Reply(true, nil)
							case "exec":
								var payload struct{ Command string }
								if ssh.Unmarshal(req.Payload, &payload) != nil {
									return
								}
								req.Reply(true, nil)
								script := payload.Command
								if runtime.GOOS == "windows" {
									// Git for Windows prints drive paths. Emulate the POSIX path namespace
									// of a Linux host for these integration fixtures, without altering git.
									script = "PATH='" + remoteHome + "/test-bin':$PATH; export PATH\n" + script
								}
								cmd := exec.CommandContext(childCtx, shell, "-c", script)
								hide(cmd)
								cmd.Env = append(os.Environ(), "HOME="+remoteHome, "TMPDIR="+remoteHome, "SHELL="+posix(shell), "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL="+filepath.ToSlash(filepath.Join(home, "empty-gitconfig")))
								input, inputErr := cmd.StdinPipe()
								if inputErr != nil {
									return
								}
								defer input.Close()
								go func() { io.Copy(input, ch); input.Close() }()
								cmd.Stdout = ch
								cmd.Stderr = ch.Stderr()
								cmd.WaitDelay = 2 * time.Second
								code := uint32(0)
								if e := cmd.Run(); e != nil {
									code = 1
									if ex, ok := e.(*exec.ExitError); ok {
										code = uint32(ex.ExitCode())
									}
								}
								ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{code}))
								return
							default:
								req.Reply(false, nil)
							}
						}
					})
				}
			})
		}
	}()
	c := remote.For(alias)
	c.ConfigFile = cfg
	h := &Host{Conn: c, closed: make(chan struct{})}
	h.stop = func() {
		c.Disconnect()
		cancel()
		listener.Close()
		<-acceptDone
		mu.Lock()
		for _, socket := range clients {
			socket.Close()
		}
		mu.Unlock()
		wg.Wait()
		close(h.closed)
	}
	t.Cleanup(h.stop)
	c.Connect()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		state, e := c.State()
		if state == remote.Connected {
			break
		}
		if state == remote.Offline {
			var re *remote.Error
			if errors.As(e, &re) {
				t.Log(re.Stderr)
			}
			t.Fatalf("loopback SSH: %v", e)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !c.Connected() {
		t.Fatal("loopback SSH connect timed out")
	}
	out, e := c.Run(nil, `mkdir -p "$HOME/repository"; cd "$HOME/repository" && pwd -P`)
	if e != nil {
		t.Fatal(e)
	}
	h.Dir = remote.Path(c.Host, strings.TrimSpace(string(out)))
	return h
}

// Support ssh -W in forwarding tests. Only loopback destinations are accepted;
// this helper is test-only and the authenticated identity is ephemeral.
func forwardTestChannel(ctx context.Context, incoming ssh.NewChannel, wg *sync.WaitGroup) {
	var address struct {
		Host       string
		Port       uint32
		Origin     string
		OriginPort uint32
	}
	if ssh.Unmarshal(incoming.ExtraData(), &address) != nil || (address.Host != "localhost" && address.Host != "127.0.0.1" && address.Host != "::1") || address.Port < 1 || address.Port > 65535 {
		incoming.Reject(ssh.Prohibited, "test loopback destinations only")
		return
	}
	wg.Go(func() {
		dialer := net.Dialer{Timeout: 3 * time.Second}
		target, err := dialer.DialContext(ctx, "tcp", fmt.Sprintf("127.0.0.1:%d", address.Port))
		if err != nil {
			incoming.Reject(ssh.ConnectionFailed, "test target unavailable")
			return
		}
		defer target.Close()
		channel, requests, err := incoming.Accept()
		if err != nil {
			return
		}
		defer channel.Close()
		go ssh.DiscardRequests(requests)
		done := make(chan struct{})
		go func() {
			select {
			case <-ctx.Done():
				target.Close()
				channel.Close()
			case <-done:
			}
		}()
		defer close(done)
		copied := make(chan struct{})
		go func() {
			io.Copy(target, channel)
			if tcp, ok := target.(*net.TCPConn); ok {
				tcp.CloseWrite()
			}
			close(copied)
		}()
		io.Copy(channel, target)
		channel.CloseWrite()
		channel.Close()
		target.Close()
		<-copied
	})
}

func posix(p string) string {
	p = filepath.ToSlash(p)
	if len(p) > 2 && p[1] == ':' {
		return "/" + strings.ToLower(p[:1]) + p[2:]
	}
	return p
}
