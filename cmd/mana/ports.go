// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/ports.go. MANA binds dialogs and terminal links to their host,
// independent of the currently selected project/session.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"net"
	"net/url"
	"strconv"
	"strings"
)

type portPrompt struct{ host, value, err string }

func (a *application) askForwardPort() {
	host := remote.HostOf(a.fileRoot())
	if host != "" {
		a.portPrompt = &portPrompt{host: host}
	}
}

func (a *application) forwardPort(host string, port int) (*remote.Forward, error) {
	c := remote.For(host)
	if !c.Connected() {
		return nil, remote.ErrOffline
	}
	f, e := c.Forward(port)
	if e == nil {
		a.status = fmt.Sprintf("Port %d of %s → localhost:%d", port, host, f.Local)
	}
	return f, e
}

func (a *application) localLink(host, link string) (string, bool) {
	u, port, ok := localPortURL(link)
	if !ok {
		return "", false
	}
	f, e := a.forwardPort(host, port)
	if e != nil {
		a.reportError("Could not forward port: " + e.Error())
		return "", false
	}
	u.Host = net.JoinHostPort("localhost", strconv.Itoa(f.Local))
	return u.String(), true
}

func localPortURL(link string) (*url.URL, int, bool) {
	u, e := url.Parse(link)
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, 0, false
	}
	switch strings.Trim(u.Hostname(), "[]") {
	case "localhost", "127.0.0.1", "0.0.0.0", "::1", "::":
	default:
		return nil, 0, false
	}
	port, e := strconv.Atoi(u.Port())
	if e != nil || port < 1 || port > 65535 {
		return nil, 0, false
	}
	return u, port, true
}

func (a *application) remoteTerminalLink(root, link string) bool {
	host := remote.HostOf(root)
	if host == "" {
		return false
	}
	if _, _, local := localPortURL(link); !local {
		return false
	}
	if to, ok := a.localLink(host, link); ok {
		a.services.OpenURL(to)
	}
	// A failed remote forward must not fall through to opening an unrelated
	// service at the same port on the user's local computer.
	return true
}

func (a *application) portsMenu(m *ui.Menu, host string) {
	for _, f := range remote.For(host).Forwards() {
		m.Submenu(fmt.Sprintf(a.tr("%d → localhost:%d"), f.Port, f.Local), func(m *ui.Menu) {
			if m.Item(a.tr("Open in Browser")).Chosen() {
				a.services.OpenURL(f.URL())
			}
			if m.Item(a.tr("Copy Address")).Chosen() {
				a.services.WriteClipboard(f.URL())
			}
			if m.Item(a.tr("Stop Forwarding")).Chosen() {
				f.Close()
			}
		})
	}
	if m.Item(a.tr("Forward a Port…")).Chosen() {
		a.portPrompt = &portPrompt{host: host}
	}
}

func (a *application) portPromptView(c *ui.Context) {
	p := a.portPrompt
	if p == nil {
		return
	}
	confirm := func() {
		port, e := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(p.value), ":")))
		if e != nil || port < 1 || port > 65535 {
			p.err = "Enter a port, from 1 to 65535."
			return
		}
		_, e = a.forwardPort(p.host, port)
		if e != nil {
			p.err = e.Error()
			return
		}
		a.portPrompt = nil
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.9))
		if a.escapeOverlay(back) {
			a.cancelCommandMacro()
			a.portPrompt = nil
		}
		back.Children(func() {
			ui.Column(c).Width(480).MaxWidthPercent(94).Padding(18).Gap(12).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label(a.tr("Forward a Port")).Children(func() {
				ui.Text(c, a.tr("Forward a Port")).FontSize(20).Bold()
				ui.Text(c, a.tr("Remote host: ")+p.host).TextColor(muted).SingleLine()
				ui.Text(c, a.tr("Local access listens on 127.0.0.1. If that port is occupied, a free port is chosen.")).FontSize(11).TextColor(muted)
				in := a.textInput(c, &p.value).Label(a.tr("Remote port")).Placeholder("3000").AutoFocus()
				if in.Submitted() {
					confirm()
				}
				if p.err != "" {
					ui.Text(c, p.err).TextColor(amber)
				}
				ui.Row(c).Gap(8).Children(func() {
					ui.Button(c, a.tr("Forward port")).OnClick(confirm)
					ui.Button(c, a.tr("Cancel port forwarding")).OnClick(func() { a.cancelCommandMacro(); a.portPrompt = nil })
				})
			})
		})
	})
}
