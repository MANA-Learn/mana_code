// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Native picker adapts fixed Mayoi main.go desktop.saveAs. An explicit local
// choice grants access to that file; relative text input keeps its old scope.
package main

import (
	"errors"
	"mana/internal/physicalpath"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
)

// validateLocalFile checks both the chosen spelling and its physical parent.
// Run on a worker: resolving aliases can access the filesystem.
func validateLocalFile(path string) error {
	if !filepath.IsAbs(path) || remote.Is(path) {
		return errors.New("choose an absolute local file path")
	}
	parent, err := physicalpath.Resolve(filepath.Dir(path))
	if err != nil {
		return err
	}
	for _, candidate := range []string{path, filepath.Join(parent, filepath.Base(path))} {
		for _, part := range strings.Split(filepath.ToSlash(candidate), "/") {
			if strings.EqualFold(part, ".git") {
				return errors.New("Git metadata is not editable here")
			}
		}
	}
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return errors.New("only regular files can be saved")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (a *application) browseSavePath(p *filePrompt) {
	if p == nil || a.filePrompt != p || p.action != "Save as" || p.doc == nil || p.workspace.closed || a.busy || remote.Is(p.doc.Root) {
		return
	}
	chooser := a.saveDialog
	if chooser == nil {
		chooser = mygo.Dialog.Save
	}
	opts := mygo.SaveDialogOptions{Parent: a.win, Title: "Save As", DefaultPath: filepath.Join(p.workspace.root, p.doc.Name()), CreateDirectories: true}
	if p.workspace.loose {
		if home, e := os.UserHomeDir(); e == nil {
			opts.DefaultPath = filepath.Join(home, p.doc.Name())
		} else {
			opts.DefaultPath = p.doc.Name()
		}
	}
	if !p.doc.Untitled() {
		opts.DefaultPath = p.doc.Path()
	}
	a.job("Choosing save path…", func() (func(), error) {
		selected, err := chooser(opts)
		rel := ""
		chosenRoot := p.workspace.root
		if err == nil && selected != "" {
			selected = filepath.Clean(selected)
			err = validateLocalFile(selected)
			if err == nil {
				rel, err = filepath.Rel(p.workspace.root, selected)
				if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					chosenRoot = filepath.Dir(selected)
					rel = filepath.Base(selected)
					err = nil
				}
				if err == nil {
					_, err = workspace.ResolvePath(chosenRoot, filepath.ToSlash(rel))
				}
			}
		}
		return func() {
			if a.filePrompt != p || p.workspace.closed {
				return
			}
			if err != nil {
				p.err = err.Error()
				return
			}
			if selected == "" {
				return
			}
			p.value = filepath.ToSlash(rel)
			if chosenRoot != p.workspace.root {
				p.value = filepath.ToSlash(selected)
			}
			p.nativePath, p.nativeRoot, p.nativeValue = selected, chosenRoot, p.value
			p.err, p.overwrite = "", nil
			a.runFileAction(p)
		}, nil
	})
}
