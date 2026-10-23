// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Local portable packaging only; never signs, installs, or uploads an app.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const maxInstalledBytes = 30_000_000

// Pinned MyGo f58e5a0d8ba9 plugins/terminal/mygo-plugin.json, windows-amd64.
const ghosttyHash = "53e8e2dd979702e8f2c48107af19be5a76efc2e88eb7cf1097218e899665da41"

var required = []string{"MANA.exe", "ghostty-vt.dll", "BUILD-INFO.json", "README.md", "LICENSE.txt", "THIRD_PARTY_NOTICES.md", "UPSTREAM.md"}
var coreLicenses = []string{"Mayoi-LICENSE.txt", "mygo-LICENSE.txt", "ghostty-LICENSE.txt", "go-LICENSE.txt", "Lucide-Feather-LICENSE.txt", "mygo-Ebiten-shader-Apache-2.0.txt"}

// All licenses emitted by the current pinned build, including optional module
// notices. Adding a dependency requires an explicit packaging review too.
var moduleLicenses = []string{
	"github.com_alecthomas_assert_v2-COPYING.txt", "github.com_alecthomas_chroma_v2-COPYING.txt", "github.com_alecthomas_repr-COPYING.txt",
	"github.com_dlclark_regexp2_v2-LICENSE.txt", "github.com_ebitengine_purego-LICENSE.txt", "github.com_egoist_mygo-LICENSE.txt",
	"github.com_fsnotify_fsnotify-LICENSE.txt", "github.com_go-text_typesetting-LICENSE.txt", "github.com_go-text_typesetting-utils-LICENSE.txt",
	"github.com_hexops_gotextdiff-LICENSE.txt", "github.com_yuin_goldmark-LICENSE.txt", "mana.local_chroma-lexers-COPYING.txt",
	"golang.org_x_crypto-LICENSE.txt", "golang.org_x_crypto-PATENTS.txt", "golang.org_x_image-LICENSE.txt", "golang.org_x_image-PATENTS.txt",
	"golang.org_x_sys-LICENSE.txt", "golang.org_x_sys-PATENTS.txt", "golang.org_x_term-LICENSE.txt", "golang.org_x_term-PATENTS.txt",
	"golang.org_x_text-LICENSE.txt", "golang.org_x_text-PATENTS.txt",
}

type metadata struct {
	Version, Target, UpdateFeed, UpdatePublicKey, ExecutableSHA256 string
	Production                                                     bool
}
type entry struct {
	name string
	data []byte
}
type result struct {
	Version        string `json:"version"`
	Target         string `json:"target"`
	InstalledBytes int64  `json:"installedBytes"`
	ArchiveSHA256  string `json:"archiveSHA256"`
	Files          int    `json:"files"`
}

func main() {
	source := flag.String("source", "", "complete production windows-amd64 distribution")
	output := flag.String("output", "", "new .zip path outside the source directory")
	flag.Parse()
	r, err := pack(*source, *output)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = json.NewEncoder(os.Stdout).Encode(r)
}

func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

func inspect(source string) ([]entry, metadata, error) {
	var files []entry
	var m metadata
	var total int64
	err := filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil || rel == "." {
			return err
		}
		name := filepath.ToSlash(rel)
		// Only a flat licenses directory and known distribution files are shipped.
		// In particular, state, logs, credentials, and development tools are rejected.
		if d.IsDir() {
			if name != "licenses" {
				return fmt.Errorf("unexpected package directory: %s", name)
			}
			return nil
		}
		knownLicense := strings.HasPrefix(name, "licenses/") && (slices.Contains(coreLicenses, d.Name()) || slices.Contains(moduleLicenses, d.Name()))
		if !slices.Contains(required, name) && !knownLicense {
			return fmt.Errorf("unexpected package file: %s", name)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("non-regular package entry: %s", name)
		}
		if info.Size() == 0 {
			return fmt.Errorf("empty package file: %s", name)
		}
		// Read bounded snapshots: later source mutations cannot change the ZIP.
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		data, readErr := io.ReadAll(io.LimitReader(f, maxInstalledBytes-total+1))
		closeErr := f.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return err
		}
		total += int64(len(data))
		if total > maxInstalledBytes {
			return errors.New("complete distribution exceeds 30 MB")
		}
		files = append(files, entry{name, data})
		return nil
	})
	if err != nil {
		return nil, m, err
	}
	lookup := make(map[string][]byte)
	for _, f := range files {
		lookup[f.name] = f.data
	}
	for _, name := range append(slices.Clone(required), licensePaths(coreLicenses)...) {
		if _, ok := lookup[name]; !ok {
			return nil, m, fmt.Errorf("missing distribution file: %s", name)
		}
	}
	if err := json.Unmarshal(lookup["BUILD-INFO.json"], &m); err != nil {
		return nil, m, err
	}
	if m.Target != "windows-amd64" || !m.Production || !regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?$`).MatchString(m.Version) {
		return nil, m, errors.New("expected a versioned production windows-amd64 build")
	}
	if digest(lookup["ghostty-vt.dll"]) != ghosttyHash {
		return nil, m, errors.New("Ghostty library does not match pinned windows-amd64 SHA-256")
	}
	info, err := buildinfo.Read(bytes.NewReader(lookup["MANA.exe"]))
	if err != nil {
		return nil, m, fmt.Errorf("read executable build info: %w", err)
	}
	settings := make(map[string]string)
	for _, s := range info.Settings {
		settings[s.Key] = s.Value
	}
	if info.Path != "mana/cmd/mana" || settings["GOOS"] != "windows" || settings["GOARCH"] != "amd64" || settings["-tags"] != "mana_bundled" {
		return nil, m, errors.New("executable must be the ordinary bundled Windows x64 editor, without diagnostic tags")
	}
	// -trimpath intentionally omits linker flags from Go's build info. Bind the
	// build-produced metadata to these exact bytes instead of claiming we can
	// independently recover the injected version or production flag from it.
	if m.ExecutableSHA256 != digest(lookup["MANA.exe"]) {
		return nil, m, errors.New("executable checksum does not match BUILD-INFO.json; rebuild with scripts/build.ps1")
	}
	// Require the actual linked modules' copyright/license texts, including local replacements.
	for _, dep := range info.Deps {
		prefix := "licenses/" + strings.ReplaceAll(dep.Path, "/", "_") + "-"
		found := false
		for name := range lookup {
			if name == prefix+"LICENSE.txt" || name == prefix+"LICENSE.txt.txt" || name == prefix+"COPYING.txt" {
				found = true
				break
			}
		}
		if !found {
			return nil, m, fmt.Errorf("missing linked module license: %s", dep.Path)
		}
	}
	return files, m, nil
}

func licensePaths(names []string) []string {
	paths := make([]string, len(names))
	for i, name := range names {
		paths[i] = "licenses/" + name
	}
	return paths
}

func pack(source, output string) (result, error) {
	var r result
	if source == "" || output == "" || !strings.HasSuffix(output, ".zip") {
		return r, errors.New("source and a new .zip output are required")
	}
	source, err := filepath.EvalSymlinks(source)
	if err != nil {
		return r, err
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return r, err
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return r, err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(output))
	if err != nil {
		return r, err
	}
	output = filepath.Join(parent, filepath.Base(output))
	if rel, err := filepath.Rel(source, output); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return r, errors.New("output must be outside source")
	}
	files, m, err := inspect(source)
	if err != nil {
		return r, err
	}
	var checksums strings.Builder
	for _, f := range files {
		r.InstalledBytes += int64(len(f.data))
		fmt.Fprintf(&checksums, "%s  %s\n", digest(f.data), f.name)
	}
	files = append(files, entry{"SHA256SUMS", []byte(checksums.String())})
	r.InstalledBytes += int64(checksums.Len())
	if r.InstalledBytes > maxInstalledBytes {
		return r, errors.New("complete distribution with checksums exceeds 30 MB")
	}
	f, err := os.OpenFile(output, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return r, err
	}
	// Keep failed output for diagnosis; never overwrite or delete another artifact.
	sum := sha256.New()
	w := zip.NewWriter(io.MultiWriter(f, sum))
	for _, file := range files {
		h := &zip.FileHeader{Name: "MANA Code/" + file.name, Method: zip.Deflate}
		h.SetMode(0644)
		if file.name == "MANA.exe" {
			h.SetMode(0755)
		}
		var dest io.Writer
		dest, err = w.CreateHeader(h)
		if err == nil {
			_, err = dest.Write(file.data)
		}
		if err != nil {
			break
		}
	}
	err = errors.Join(err, w.Close(), f.Close())
	if err != nil {
		return r, err
	}
	r.Version, r.Target, r.Files, r.ArchiveSHA256 = m.Version, m.Target, len(files), hex.EncodeToString(sum.Sum(nil))
	return r, nil
}
