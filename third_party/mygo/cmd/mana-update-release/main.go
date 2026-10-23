// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Narrow adaptation of pinned MyGo cmd/mygo/updates.go writeArchive/writeSigned.
// Uses the original archive/signature protocol; never uploads or creates keys.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo/internal/update"
)

type options struct{ source, output, target, version, publicKey, archiveURL, notes string }

func main() {
	var o options
	flag.StringVar(&o.source, "source", "", "complete app directory, or .app bundle on macOS")
	flag.StringVar(&o.output, "output", "", "new output directory outside the app")
	flag.StringVar(&o.target, "target", "", "windows-amd64, darwin-amd64, darwin-arm64 or linux-amd64")
	flag.StringVar(&o.version, "version", "", "release semantic version")
	flag.StringVar(&o.publicKey, "public-key", "", "base64 public key embedded in the released app")
	flag.StringVar(&o.archiveURL, "archive-url", "", "future public HTTPS URL of this archive")
	flag.StringVar(&o.notes, "notes", "", "release notes text")
	flag.Parse()
	if err := publish(o, os.Getenv("MANA_UPDATE_PRIVATE_KEY")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Signed archive and manifest prepared locally; nothing uploaded.")
}

func publish(o options, privateText string) error {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?$`).MatchString(o.version) {
		return errors.New("invalid release version")
	}
	if o.target != "windows-amd64" && o.target != "darwin-amd64" && o.target != "darwin-arm64" && o.target != "linux-amd64" {
		return errors.New("unsupported release target")
	}
	u, err := url.Parse(o.archiveURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return errors.New("archive URL must be a public HTTPS URL without credentials or fragment")
	}
	name := filepath.Base(u.Path)
	if !strings.HasSuffix(name, ".tar.gz") {
		return errors.New("archive URL must name a .tar.gz file")
	}
	public, err := update.ParsePublicKey(o.publicKey)
	if err != nil {
		return err
	}
	key, err := update.ParsePrivateKey(privateText)
	if err != nil {
		return errors.New("MANA_UPDATE_PRIVATE_KEY must contain a base64 Ed25519 private key")
	}
	if base64.StdEncoding.EncodeToString(key.Public().(ed25519.PublicKey)) != base64.StdEncoding.EncodeToString(public) {
		return errors.New("signing key does not match the app's public key")
	}
	if o.source == "" || o.output == "" {
		return errors.New("source and output are required")
	}
	source, err := filepath.Abs(o.source)
	if err != nil {
		return err
	}
	if source, err = filepath.EvalSymlinks(source); err != nil {
		return err
	}
	output, err := filepath.Abs(o.output)
	if err != nil {
		return err
	}
	// Output's parent must exist, so aliases cannot put the archive in itself.
	parent, err := filepath.EvalSymlinks(filepath.Dir(output))
	if err != nil {
		return err
	}
	output = filepath.Join(parent, filepath.Base(output))
	if rel, err := filepath.Rel(source, output); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return errors.New("release output must be outside the app directory")
	}
	if _, err := os.Lstat(output); err == nil || !os.IsNotExist(err) {
		return errors.New("output must be a new directory")
	}
	root, entries := source, []string{}
	if strings.HasPrefix(o.target, "darwin-") {
		if !strings.HasSuffix(source, ".app") {
			return errors.New("macOS update source must be an .app bundle")
		}
		root, entries = filepath.Dir(source), []string{filepath.Base(source)}
	} else {
		items, err := os.ReadDir(source)
		if err != nil {
			return err
		}
		for _, item := range items {
			entries = append(entries, item.Name())
		}
	}
	exe, library, resources := "mana", "libghostty-vt.so", source
	if o.target == "windows-amd64" {
		exe, library = "MANA.exe", "ghostty-vt.dll"
	}
	if strings.HasPrefix(o.target, "darwin-") {
		exe, library, resources = "Contents/MacOS/mana", "libghostty-vt.dylib", filepath.Join(source, "Contents/Resources")
	}
	for _, name := range []string{filepath.Join(source, exe), filepath.Join(resources, library), filepath.Join(resources, "LICENSE.txt"), filepath.Join(resources, "licenses/Mayoi-LICENSE.txt"), filepath.Join(resources, "licenses/ghostty-LICENSE.txt")} {
		if info, err := os.Stat(name); err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("incomplete distribution: %s", name)
		}
	}
	var build struct {
		Version, Target, UpdateFeed, UpdatePublicKey string
		Production                                   bool
	}
	metadata, err := os.ReadFile(filepath.Join(resources, "BUILD-INFO.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(metadata, &build); err != nil {
		return err
	}
	if build.Version != o.version || build.Target != o.target || build.UpdatePublicKey != strings.TrimSpace(o.publicKey) || !build.Production || build.UpdateFeed == "" {
		return errors.New("source build metadata must match release version, target, production mode and update public key/feed")
	}
	var bytes int64
	err = filepath.WalkDir(source, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path != source && strings.HasPrefix(d.Name(), ".") {
			return fmt.Errorf("unexpected hidden release entry: %s", path)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("unexpected release symlink: %s", path)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !d.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported release entry: %s", path)
		}
		if info.Mode().IsRegular() {
			bytes += info.Size()
		}
		return nil
	})
	if err != nil {
		return err
	}
	if bytes > 30000000 {
		return errors.New("complete distribution exceeds 30 MB")
	}
	if err := os.Mkdir(output, 0755); err != nil {
		return err
	}
	archive := filepath.Join(output, name)
	executable := exe
	if strings.HasPrefix(o.target, "darwin-") {
		executable = filepath.Join(filepath.Base(source), exe)
	}
	size, signature, err := writeSigned(archive, key, func(w io.Writer) error {
		return update.WriteArchiveWithExecutables(w, root, entries, []string{executable})
	})
	if err != nil {
		return err
	}
	m := update.Manifest{Version: o.version, Notes: o.notes, Date: time.Now().UTC().Format(time.RFC3339), URL: o.archiveURL, Size: size, Signature: signature}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(output, update.ManifestName(o.target)), append(data, '\n'), 0644)
}

// Adapted directly from the pinned upstream writeSigned implementation.
func writeSigned(path string, key ed25519.PrivateKey, write func(io.Writer) error) (int64, string, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return 0, "", err
	}
	sum := sha256.New()
	err = write(io.MultiWriter(f, sum))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return 0, "", err
	}
	return info.Size(), update.Sign(key, sum.Sum(nil)), nil
}
