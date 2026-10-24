package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"strings"
	"sync"
	"time"
)

type sshView struct {
	conn        *remote.Conn
	state       remote.State
	err         string
	unsubscribe func()
	released    <-chan struct{}
}

func (a *application) watchSSH(host string) *sshView {
	if a.sshHosts == nil {
		a.sshHosts = map[string]*sshView{}
	}
	if v := a.sshHosts[host]; v != nil {
		return v
	}
	c := remote.For(host)
	c.Acquire()
	v := &sshView{conn: c}
	a.sshHosts[host] = v
	unsub := c.Subscribe(func() { a.post(func() { a.sshChanged(host) }) })
	var once sync.Once
	done := make(chan struct{})
	v.released = done
	v.unsubscribe = func() { once.Do(func() { unsub(); go func() { c.Release(); close(done) }() }) }
	a.sshChanged(host)
	return v
}
func (a *application) sshChanged(host string) {
	v := a.sshHosts[host]
	if v == nil {
		return
	}
	old := v.state
	v.state, _ = v.conn.State()
	if v.state != old {
		for root, f := range a.files {
			if remote.HostOf(root) == host {
				f.invalidateBlame()
				f.invalidateEditorChanges()
				f.resetGitMetadata()
			}
		}
	}
	_, e := v.conn.State()
	v.err = ""
	if e != nil {
		v.err = e.Error()
	}
	if v.state == remote.Connected && old != remote.Connected {
		for root, f := range a.files {
			if remote.HostOf(root) == host {
				f.tree.Refresh()
				f.stale = true
				for _, d := range f.docs {
					a.checkDisk(f, d, false)
				}
			}
		}
		for _, s := range a.sessions {
			if remote.HostOf(s.data.Dir) == host {
				a.refreshSession(s)
			}
		}
	}
	if v.state == remote.Offline && old == remote.Connected {
		for _, s := range a.sessions {
			if remote.HostOf(s.data.Dir) == host {
				a.alert(s, "SSH disconnected; reconnect before continuing")
				if a.selected == s {
					a.preview = nil
					a.hunkPreview = nil
				}
			}
		}
	}
}
func connectSSH(ctx context.Context, c *remote.Conn) error {
	changes := make(chan struct{}, 1)
	unsub := c.Subscribe(func() {
		select {
		case changes <- struct{}{}:
		default:
		}
	})
	defer unsub()
	c.Connect()
	for {
		state, e := c.State()
		switch state {
		case remote.Connected:
			return nil
		case remote.Offline:
			if e != nil {
				return e
			}
			return remote.ErrOffline
		}
		select {
		case <-ctx.Done():
			c.Disconnect()
			return ctx.Err()
		case <-changes:
		}
	}
}
func (a *application) openSSH() {
	if a.busy {
		return
	}
	a.sshDialog = true
	if a.sshURL == "" {
		a.sshURL = "ssh://"
	}
	a.job("Reading SSH aliases…", func() (func(), error) { hosts := remote.ConfigHosts(); return func() { a.sshAliases = hosts }, nil })
}
func (a *application) connectProject() {
	target, e := remote.ParseURL(strings.TrimSpace(a.sshURL))
	if e != nil {
		a.reportError(e.Error())
		return
	}
	host, rp, _ := remote.Split(target)
	v := a.watchSSH(host)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	a.sshCancel = cancel
	lookup := a.folderLookup()
	a.job("Connecting to SSH · "+host, func() (func(), error) {
		e := connectSSH(ctx, v.conn)
		if e == nil {
			info := v.conn.Info()
			if info.OS != "Linux" && info.OS != "Darwin" {
				e = errors.New("remote hosts must use Linux or macOS")
			}
		}
		if e == nil && rp == "/" {
			target = remote.Path(host, v.conn.Info().Home)
		}
		var root string
		var sessions bool
		if e == nil {
			root, sessions, e = lookup.resolve(target)
		}
		if e == nil {
			e = ctx.Err()
		}
		cancel()
		return func() {
			a.sshCancel = nil
			if !a.sshDialog {
				return
			}
			if e != nil {
				a.reportError("SSH: " + e.Error())
				return
			}
			owner := a.switchFolder(root, sessions)
			a.sshDialog = false
			if owner != nil {
				owner.fileSpace()
				owner.status = "SSH connected · " + owner.status
			}
		}, nil
	})
}
func (a *application) reconnectSSH(host string) {
	if a.busy {
		return
	}
	v := a.watchSSH(host)
	a.job("Reconnecting SSH · "+host, func() (func(), error) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
		defer cancel()
		e := connectSSH(ctx, v.conn)
		return func() {
			a.sshChanged(host)
			if e != nil {
				a.reportError("SSH: " + e.Error())
			} else {
				a.status = "SSH connected. Review file conflicts before saving."
			}
		}, nil
	})
}
func (a *application) disconnectSSH(host string) {
	if a.busy {
		return
	}
	a.eachTerminal(func(s *sessionView) {
		if remote.HostOf(s.data.Dir) == host && s.term != nil {
			a.cancelTerminalTransfers(s)
			s.generation++
			s.term.Close()
			s.term = nil
			s.running = false
			s.message = "SSH disconnected"
		}
	})
	a.preview = nil
	a.hunkPreview = nil
	if v := a.sshHosts[host]; v != nil {
		go v.conn.Disconnect()
	}
}
func (a *application) launchCommand(s *sessionView, command string) {
	if c, rp, ok := remote.Lookup(s.data.Dir); ok {
		if !c.Connected() {
			a.status = "Reconnect SSH before starting an agent."
			return
		}
		a.launch(s, c.TerminalRun(rp, command))
		return
	}
	a.launch(s, shell(command))
}
func (a *application) sshStatus(c *ui.Context) {
	host := remote.HostOf(a.project)
	if host == "" {
		return
	}
	v := a.watchSSH(host)
	ui.Row(c).Wrap().Gap(8).Children(func() {
		ui.Text(c, fmt.Sprintf(a.tr("SSH · %s · %s"), host, v.state)).TextColor(accent).Grow(1)
		if v.err != "" {
			ui.Text(c, v.err).TextColor(amber).SingleLine().Grow(1)
		}
		ui.Button(c, a.tr("Reconnect SSH")).Disabled(a.busy || v.state == remote.Connecting).OnClick(func() { a.reconnectSSH(host) })
		ui.Button(c, a.tr("Disconnect SSH")).Disabled(a.busy || v.state == remote.Offline).OnClick(func() { a.disconnectSSH(host) })
		ui.Button(c, fmt.Sprintf(a.tr("Ports · %d"), len(v.conn.Forwards()))).Menu(func(m *ui.Menu) { a.portsMenu(m, host) })
	})
}
func (a *application) sshDialogView(c *ui.Context) {
	if !a.sshDialog {
		return
	}
	ui.Column(c.Key("ssh-connect")).Padding(14).Gap(8).Background(panel).Children(func() {
		ui.Text(c, a.tr("REMOTE SSH · Linux / macOS host")).Bold()
		ui.Text(c, a.tr("Use a trusted SSH config alias or ssh://user@host:port/path. Keys and ssh-agent are managed by OpenSSH.")).FontSize(11).TextColor(muted)
		ui.Row(c).Gap(8).Children(func() {
			a.textInput(c, &a.sshURL).Label(a.tr("SSH URL")).Grow(1).Disabled(a.busy)
			ui.Button(c, a.tr("Connect SSH project")).Disabled(a.busy).OnClick(a.connectProject)
			ui.Button(c, a.tr("Cancel SSH")).OnClick(func() {
				if a.sshCancel != nil {
					a.sshCancel()
				}
				a.sshDialog = false
			})
		})
		if len(a.sshAliases) > 0 {
			ui.ScrollHorizontal(c).Height(30).Children(func() {
				ui.Row(c).Gap(6).Children(func() {
					for _, host := range a.sshAliases {
						ui.Button(c, host).Disabled(a.busy).OnClick(func() { a.sshURL = "ssh://" + host + "/" })
					}
				})
			})
		}
	})
}

func sshOnline(root string) bool {
	if c, _, ok := remote.Lookup(root); ok {
		return c.Connected()
	}
	return true
}
