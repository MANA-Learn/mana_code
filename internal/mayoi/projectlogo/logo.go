// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extracted from Mayoi cmd/mayoi/projects.go logoCandidates through decodeDIB
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA uses its shared bounded
// image reader and provides the application-owned background scan separately.
package projectlogo

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/egoist/mygo/ui"
	xdraw "golang.org/x/image/draw"
	"mana/internal/mayoi/imageview"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
)

// Load resolves and decodes a project icon using the pinned upstream order.
func Load(dir string) ui.ImageSource        { return loadProjectLogo(dir) }
func readImage(path string) ([]byte, error) { return imageview.ReadLimit(path, 64<<20) }

// logoCandidates are a project's favicon or logo files, in order: the
// root and public/ first, then app/, src/ and the asset folders. A gif
// would animate on the rail.
var logoCandidates = []string{
	"favicon.svg", "favicon.ico", "favicon.png", "favicon.webp",
	"logo.svg", "logo.png", "logo.webp",
	"icon.svg", "icon.png", "icon.webp",
	"public/favicon.svg", "public/favicon.ico", "public/favicon.png", "public/favicon.webp",
	"public/logo.svg", "public/logo.png", "public/logo.webp",
	"public/icon.svg", "public/icon.png", "public/icon.webp",
	"public/apple-touch-icon.png",
	"app/favicon.ico", "app/favicon.png", "app/favicon.webp",
	"app/icon.svg", "app/icon.png", "app/icon.webp", "app/icon.ico",
	"app/apple-icon.png",
	"src/favicon.ico", "src/favicon.svg",
	"src/app/favicon.ico", "src/app/icon.svg", "src/app/icon.png", "src/app/icon.ico",
	"src/app/apple-icon.png",
	"src/assets/logo.svg", "src/assets/logo.png",
	"assets/icon.svg", "assets/icon.png",
	"assets/logo.svg", "assets/logo.png",
	"static/logo.svg", "static/logo.png",
}

// iconSourceFiles may declare the icon with a <link rel="icon"> or icon
// metadata, for names no candidate has.
var iconSourceFiles = []string{
	"index.html",
	"public/index.html",
	"src/index.html",
	"site/index.html",
	"docs/index.html",
	"app/layout.tsx",
	"src/app/layout.tsx",
	"app/routes/__root.tsx",
	"src/routes/__root.tsx",
	"app/root.tsx",
	"src/root.tsx",
}

var (
	linkTagRe  = regexp.MustCompile(`(?i)<link\b[^>]*>`)
	relAttrRe  = regexp.MustCompile(`(?i)\srel\s*=\s*["']([^"']+)["']`)
	hrefAttrRe = regexp.MustCompile(`(?i)\shref\s*=\s*["']([^"']+)["']`)
	iconRelRe  = regexp.MustCompile(`(?:[{,\s])rel\s*:\s*["']([^"']+)["']`)
	iconHrefRe = regexp.MustCompile(`(?:[{,\s])href\s*:\s*["']([^"'?#]+)`)
	iconURLRe  = regexp.MustCompile(`(?:[{,\s])url\s*:\s*["']([^"'?#]+)`)
	iconStrRe  = regexp.MustCompile(`(?:[{,\s])icon\s*:\s*["']([^"'?#]+)["']`)
	iconAppRe  = regexp.MustCompile(`(?:[{,\s])apple\s*:\s*["']([^"'?#]+)["']`)
)

// extractIconHref is the icon an HTML or TSX source declares, or "": its
// path, with the leading slash of one from the site's root.
func extractIconHref(source string) string {
	for _, tag := range linkTagRe.FindAllString(source, -1) {
		rel := relAttrRe.FindStringSubmatch(tag)
		if rel == nil || !hasIconRel(rel[1]) {
			continue
		}
		href := hrefAttrRe.FindStringSubmatch(tag)
		if href == nil {
			continue
		}
		if clean := declaredIconHref(href[1]); clean != "" {
			return clean
		}
	}
	// Icon metadata counts when rel and href share a brace-free run.
	// Next.js metadata also names icons with url:, or a bare icon: or apple: path.
	for _, run := range strings.Split(source, "}") {
		if rel := iconRelRe.FindStringSubmatch(run); rel != nil && hasIconRel(rel[1]) {
			if href := iconHrefRe.FindStringSubmatch(run); href != nil {
				if clean := declaredIconHref(href[1]); clean != "" {
					return clean
				}
			}
			if url := iconURLRe.FindStringSubmatch(run); url != nil {
				if clean := declaredIconHref(url[1]); clean != "" {
					return clean
				}
			}
			continue
		}
		for _, re := range []*regexp.Regexp{iconStrRe, iconAppRe} {
			if m := re.FindStringSubmatch(run); m != nil {
				if clean := declaredIconHref(m[1]); clean != "" {
					return clean
				}
			}
		}
	}
	return ""
}

// hasIconRel reports whether a rel names an icon.
func hasIconRel(rel string) bool {
	for _, f := range strings.Fields(strings.ToLower(rel)) {
		if f == "icon" || f == "apple-touch-icon" {
			return true
		}
	}
	return false
}

// cleanIconHref takes the path of an icon href, or "" for a data URI, a
// remote URL, nothing, or a path outside the project.
func cleanIconHref(href string) string {
	href = strings.TrimSpace(href)
	if i := strings.IndexAny(href, "?#"); i >= 0 {
		href = href[:i]
	}
	if href == "" || strings.HasPrefix(href, "data:") || strings.Contains(href, "://") ||
		strings.HasPrefix(href, "//") {
		return ""
	}
	href = strings.TrimPrefix(strings.TrimPrefix(href, "./"), "/")
	if href == "" || strings.HasSuffix(href, "/") {
		return ""
	}
	// Outside the project is not an icon of it.
	for _, seg := range strings.FieldsFunc(href, func(r rune) bool { return r == '/' || r == '\\' }) {
		if seg == ".." {
			return ""
		}
	}
	return href
}

// declaredIconHref is cleanIconHref of href, keeping the leading slash of
// a path from the site's root.
func declaredIconHref(href string) string {
	clean := cleanIconHref(href)
	if clean != "" && strings.HasPrefix(strings.TrimSpace(href), "/") {
		return "/" + clean
	}
	return clean
}

// resolveIconHref maps an icon href, declared by a source in base, a slash
// folder of the project or "" for its root, to the files it may be. A
// relative href is of base first. A leading slash names the static
// folder, public/, then the root, then base as the root of a site of its
// own, such as site/.
func resolveIconHref(href, base string) []string {
	clean := cleanIconHref(href)
	if clean == "" {
		return nil
	}
	inBase := clean
	if base != "" {
		inBase = base + "/" + clean
	}
	paths := []string{inBase, "public/" + clean, clean}
	if strings.HasPrefix(strings.TrimSpace(href), "/") {
		paths = []string{"public/" + clean, clean, inBase}
	}
	var out []string
	for _, p := range paths {
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// inDir is the path of rel, a slash path, in dir: a folder of this
// machine or of a host.
func inDir(dir, rel string) string {
	if host, base, ok := remote.Split(dir); ok {
		return remote.Path(host, path.Join(base, rel))
	}
	return filepath.Join(dir, filepath.FromSlash(rel))
}

// regularFiles are those of paths that are regular files, in order, at
// one round trip for the files of a host. A host that cannot be asked
// has none.
func regularFiles(paths []string) []string {
	infos, _ := vfs.StatMany(paths)
	var files []string
	for _, p := range paths {
		if info, ok := infos[p]; ok && info.Mode().IsRegular() {
			files = append(files, p)
		}
	}
	return files
}

// logoFiles are the favicon or logo files in dir, in order of preference.
func logoFiles(dir string) []string {
	paths := make([]string, len(logoCandidates))
	for i, rel := range logoCandidates {
		paths[i] = inDir(dir, rel)
	}
	return regularFiles(paths)
}

// findProjectLogo is the first favicon or logo file in dir, or "" when it
// has none.
func findProjectLogo(dir string) string {
	if files := logoFiles(dir); len(files) > 0 {
		return files[0]
	}
	return ""
}

// iconSourceHead is how much of a source file the icon declaration is
// read from: the head holds it, and a minified bundle must not cost
// megabytes of regex.
const iconSourceHead = 64 << 10

// readIconSource reads the head of a source file that may declare the
// icon. A file of this machine opens without blocking, as readImage does:
// a FIFO must neither stall the scan nor leak its goroutine.
func readIconSource(path string) ([]byte, error) {
	if remote.Is(path) {
		return vfs.ReadFileLimit(path, iconSourceHead)
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil {
		return nil, err
	} else if !info.Mode().IsRegular() {
		return nil, errors.New("the file is not a regular file")
	}
	return io.ReadAll(io.LimitReader(f, iconSourceHead))
}

// findIconFromSource is the icon the project's sources declare, or "".
func findIconFromSource(dir string) string {
	paths := make([]string, len(iconSourceFiles))
	for i, rel := range iconSourceFiles {
		paths[i] = inDir(dir, rel)
	}
	for _, path := range regularFiles(paths) {
		data, err := readIconSource(path)
		if err != nil {
			continue
		}
		href := extractIconHref(string(data))
		if href == "" {
			continue
		}
		base := pathDir(iconSourceFiles[slices.Index(paths, path)])
		var cands []string
		for _, cand := range resolveIconHref(href, base) {
			cands = append(cands, inDir(dir, cand))
		}
		if files := regularFiles(cands); len(files) > 0 {
			return files[0]
		}
	}
	return ""
}

// pathDir is the folder of rel, a slash path, or "" for the root.
func pathDir(rel string) string {
	if d := path.Dir(rel); d != "." {
		return d
	}
	return ""
}

// mygoConfigFiles are the configurations of a mygo app, which may name
// its icon.
var mygoConfigFiles = []string{"mygo.json", "mygo.config.ts"}

// mygoIconDefault is the icon of a mygo app whose configuration names none.
const mygoIconDefault = "resources/icon.png"

// findMygoIcon is the icon of the mygo app in dir, or "" when it is not
// one or its icon is missing.
func findMygoIcon(dir string) string {
	paths := make([]string, len(mygoConfigFiles))
	for i, rel := range mygoConfigFiles {
		paths[i] = inDir(dir, rel)
	}
	for _, p := range regularFiles(paths) {
		data, err := readIconSource(p)
		if err != nil {
			continue
		}
		icon := mygoConfigIcon(p, data)
		if icon == "" {
			icon = mygoIconDefault
		}
		if files := regularFiles([]string{inDir(dir, icon)}); len(files) > 0 {
			return files[0]
		}
	}
	return ""
}

// mygoConfigIcon is the icon a mygo configuration names, a slash path of
// the project, or "".
func mygoConfigIcon(path string, data []byte) string {
	if strings.HasSuffix(path, ".json") {
		var cfg struct {
			Icon string `json:"icon"`
		}
		if json.Unmarshal(data, &cfg) != nil {
			return ""
		}
		return cleanIconHref(cfg.Icon)
	}
	if m := iconStrRe.FindSubmatch(data); m != nil {
		return cleanIconHref(string(m[1]))
	}
	return ""
}

// nativeIconDirs may hold a macOS app's .icns: an app's Resources, a Tauri
// app's icons, an Electron app's build resources, or the root.
var nativeIconDirs = []string{
	"Resources", "app/Resources", "macos/Resources", "src-tauri/icons", "build", "",
}

// skipIconDirs are top-level folders not looked in for an asset catalog:
// dependencies and builds.
var skipIconDirs = map[string]bool{
	"node_modules": true, "vendor": true, "build": true, "dist": true, "out": true,
	"target": true, "Pods": true, "DerivedData": true,
}

// maxIconDirs is how many top-level folders are looked in for an asset
// catalog.
const maxIconDirs = 32

// findNativeIcons are a macOS app's icon files in dir, in order of
// preference: the .icns of its resources, then the pictures of the app
// icon sets of the asset catalogs in the root or a top-level folder,
// nearest the rail's size first. A folder of a host costs a round trip
// for each step: the folders, the top-level ones, the catalogs, and each
// icon set.
func findNativeIcons(dir string) []string {
	dirs := make([]string, len(nativeIconDirs))
	for i, rel := range nativeIconDirs {
		dirs[i] = dir
		if rel != "" {
			dirs[i] = inDir(dir, rel)
		}
	}
	lists, _, err := vfs.ReadDirs(dirs)
	if err != nil {
		return nil
	}
	var icons []string
	for _, d := range dirs {
		for _, e := range sortedEntries(lists[d]) {
			if !e.Dir && strings.EqualFold(path.Ext(e.Name), ".icns") {
				icons = append(icons, inDir(d, e.Name))
			}
		}
	}
	var catalogs, subs []string
	for _, e := range sortedEntries(lists[dir]) {
		switch {
		case !e.Dir:
		case strings.HasSuffix(e.Name, ".xcassets"):
			catalogs = append(catalogs, inDir(dir, e.Name))
		case !strings.HasPrefix(e.Name, ".") && !skipIconDirs[e.Name] && len(subs) < maxIconDirs:
			subs = append(subs, inDir(dir, e.Name))
		}
	}
	if len(subs) > 0 {
		sublists, _, err := vfs.ReadDirs(subs)
		if err != nil {
			return icons
		}
		for _, d := range subs {
			for _, e := range sortedEntries(sublists[d]) {
				if e.Dir && strings.HasSuffix(e.Name, ".xcassets") {
					catalogs = append(catalogs, inDir(d, e.Name))
				}
			}
		}
	}
	if len(catalogs) == 0 {
		return icons
	}
	catlists, _, err := vfs.ReadDirs(catalogs)
	if err != nil {
		return icons
	}
	for _, c := range catalogs {
		var sets []string
		for _, e := range sortedEntries(catlists[c]) {
			if e.Dir && strings.HasSuffix(e.Name, ".appiconset") {
				sets = append(sets, e.Name)
			}
		}
		// AppIcon is the app's, before another set such as one of a beta.
		if i := slices.Index(sets, "AppIcon.appiconset"); i > 0 {
			sets = slices.Insert(slices.Delete(sets, i, i+1), 0, "AppIcon.appiconset")
		}
		for _, set := range sets {
			setDir := inDir(c, set)
			data, err := readIconSource(inDir(setDir, "Contents.json"))
			if err != nil {
				continue
			}
			for _, name := range appIconFiles(data) {
				icons = append(icons, inDir(setDir, name))
			}
		}
	}
	return regularFiles(icons)
}

// sortedEntries are es by name: a host need not list a folder in order.
func sortedEntries(es []vfs.Entry) []vfs.Entry {
	es = slices.Clone(es)
	slices.SortFunc(es, func(a, b vfs.Entry) int { return cmp.Compare(a.Name, b.Name) })
	return es
}

// appIconFiles are the png pictures an app icon set's Contents.json lists,
// nearest the rail's size first.
func appIconFiles(contents []byte) []string {
	var set struct {
		Images []struct {
			Filename string `json:"filename"`
			Size     string `json:"size"`
			Scale    string `json:"scale"`
		} `json:"images"`
	}
	if json.Unmarshal(contents, &set) != nil {
		return nil
	}
	type pic struct {
		name string
		side int
	}
	var pics []pic
	for _, im := range set.Images {
		// A picture is beside Contents.json, never in a folder of it.
		if !strings.EqualFold(path.Ext(im.Filename), ".png") || strings.ContainsAny(im.Filename, `/\`) ||
			slices.ContainsFunc(pics, func(p pic) bool { return p.name == im.Filename }) {
			continue
		}
		w, _, _ := strings.Cut(im.Size, "x")
		side, _ := strconv.ParseFloat(w, 64)
		scale := 1.0
		if s, err := strconv.ParseFloat(strings.TrimSuffix(im.Scale, "x"), 64); err == nil && s > 0 {
			scale = s
		}
		pics = append(pics, pic{im.Filename, int(side * scale)})
	}
	slices.SortStableFunc(pics, func(a, b pic) int { return nearestSide(a.side, b.side) })
	names := make([]string, len(pics))
	for i, p := range pics {
		names[i] = p.name
	}
	return names
}

// nearestSide orders sides nearest the rail's first: the smallest no
// smaller than logoSide, the larger ones after it, then the smaller ones,
// largest first.
func nearestSide(a, b int) int {
	if big := a >= logoSide; big != (b >= logoSide) {
		if big {
			return -1
		}
		return 1
	}
	if a >= logoSide {
		return cmp.Compare(a, b)
	}
	return cmp.Compare(b, a)
}

// loadProjectLogo decodes the project's favicon or logo, or nil when it
// has none or what it has does not decode: its well-known files, a mygo
// app's icon, the icon its sources declare, then a macOS app's icon.
func loadProjectLogo(dir string) ui.ImageSource {
	for _, path := range logoFiles(dir) {
		if src := decodeProjectLogo(path); src != nil {
			return src
		}
	}
	for _, find := range []func(string) string{findMygoIcon, findIconFromSource} {
		if path := find(dir); path != "" {
			if src := decodeProjectLogo(path); src != nil {
				return src
			}
		}
	}
	for _, path := range findNativeIcons(dir) {
		if src := decodeProjectLogo(path); src != nil {
			return src
		}
	}
	return nil
}

// decodeProjectLogo decodes one icon file, or nil.
func decodeProjectLogo(path string) ui.ImageSource {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".svg":
		data, err := readImage(path)
		if err != nil {
			return nil
		}
		s, err := ui.ParseSVG(data)
		if err != nil {
			return nil
		}
		if w, h := s.Size(); w <= 0 || h <= 0 {
			return nil
		}
		return s
	case ".ico":
		data, err := readImage(path)
		if err != nil {
			return nil
		}
		img, err := decodeICO(data)
		if err != nil {
			return nil
		}
		return logoBitmap(img)
	case ".icns":
		data, err := readImage(path)
		if err != nil {
			return nil
		}
		img, err := decodeICNS(data)
		if err != nil {
			return nil
		}
		return logoBitmap(img)
	}
	data, err := readImage(path)
	if err != nil {
		return nil
	}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil ||
		cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxIconPixels/int64(cfg.Height) {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	return logoBitmap(img)
}

// logoSide is the most pixels on a side a logo keeps once decoded: the
// rail shows it at 24 DIPs, and each project holds its own for as long as
// it is open.
const logoSide = 96

// logoBitmap is img for the rail, scaled down to logoSide when larger.
func logoBitmap(img image.Image) *ui.Bitmap {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if side := max(w, h); side > logoSide {
		s := float64(logoSide) / float64(side)
		dst := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(w)*s)), max(1, int(float64(h)*s))))
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Src, nil)
		img = dst
	}
	return ui.NewBitmap(img)
}

// maxIconPixels is the largest an icon entry decodes at: favicons are
// small, and a lying header must not allocate without bound.
const maxIconPixels = 4096 * 4096

// decodeICO decodes a favicon.ico: its entries largest first, taking the
// first that decodes, PNG or 32-bit BMP.
func decodeICO(data []byte) (image.Image, error) {
	if len(data) < 6 || data[0] != 0 || data[1] != 0 || data[2] != 1 || data[3] != 0 {
		return nil, errors.New("not an icon file")
	}
	n := int(data[4]) | int(data[5])<<8
	type entry struct {
		at, size int
		png      bool
	}
	var entries []entry
	for i := 0; i < n; i++ {
		off := 6 + i*16
		if off+16 > len(data) {
			break
		}
		size := int(binary.LittleEndian.Uint32(data[off+8:]))
		at := int(binary.LittleEndian.Uint32(data[off+12:]))
		if size <= 0 || at < 0 || at+size > len(data) {
			continue
		}
		entries = append(entries, entry{at, size, isPNG(data[at:])})
	}
	slices.SortStableFunc(entries, func(a, b entry) int {
		if a.size != b.size {
			return b.size - a.size
		}
		if a.png != b.png {
			if a.png {
				return -1
			}
			return 1
		}
		return 0
	})
	for _, e := range entries {
		entry := data[e.at : e.at+e.size]
		if e.png {
			// The entry's own dimensions, not the directory's: a lying
			// header must not allocate without bound.
			if cfg, err := png.DecodeConfig(bytes.NewReader(entry)); err != nil ||
				int64(cfg.Width) <= 0 || int64(cfg.Height) <= 0 ||
				int64(cfg.Width) > maxIconPixels/int64(cfg.Height) {
				continue
			}
			if img, err := png.Decode(bytes.NewReader(entry)); err == nil {
				return img, nil
			}
			continue
		}
		if img, err := decodeDIB(entry); err == nil {
			return img, nil
		}
	}
	return nil, errors.New("the icon has no picture")
}

// decodeICNS decodes a macOS app's .icns: its PNG entries nearest the
// rail's size first, taking the first that decodes. The older entries,
// run-length coded or JPEG 2000, are skipped: an icns of today has PNG
// ones too.
func decodeICNS(data []byte) (image.Image, error) {
	if len(data) < 8 || string(data[:4]) != "icns" {
		return nil, errors.New("not an icns file")
	}
	type entry struct {
		data []byte
		side int
	}
	var entries []entry
	for at := 8; at+8 <= len(data); {
		n := int(binary.BigEndian.Uint32(data[at+4:]))
		if n < 8 || n > len(data)-at {
			break
		}
		body := data[at+8 : at+n]
		at += n
		if !isPNG(body) {
			continue
		}
		// The entry's own dimensions: a lying header must not allocate
		// without bound.
		cfg, err := png.DecodeConfig(bytes.NewReader(body))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 ||
			int64(cfg.Width) > maxIconPixels/int64(cfg.Height) {
			continue
		}
		entries = append(entries, entry{body, max(cfg.Width, cfg.Height)})
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return nearestSide(a.side, b.side) })
	for _, e := range entries {
		if img, err := png.Decode(bytes.NewReader(e.data)); err == nil {
			return img, nil
		}
	}
	return nil, errors.New("the icon has no picture")
}

// isPNG reports whether data starts with a PNG's magic.
func isPNG(data []byte) bool {
	return len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n"
}

// decodeDIB decodes the 32-bit BMP of an icon entry.
func decodeDIB(data []byte) (image.Image, error) {
	if len(data) < 40 || binary.LittleEndian.Uint32(data) != 40 {
		return nil, errors.New("not a 32-bit icon picture")
	}
	// int64 throughout: a lying header must neither overflow nor
	// allocate without bound.
	w := int64(int32(binary.LittleEndian.Uint32(data[4:])))
	hh := int64(int32(binary.LittleEndian.Uint32(data[8:])))
	if w <= 0 || w > maxIconPixels {
		return nil, errors.New("not a 32-bit icon picture")
	}
	h, topDown := hh/2, false
	if hh < 0 {
		// Top-down: the height is negative, doubled or not, so what the
		// bytes hold decides.
		h, topDown = -hh, true
		if h%2 == 0 {
			if half := h / 2; half > 0 && int64(len(data)) < 40+w*h*4 && int64(len(data)) >= 40+w*half*4 {
				h = half
			}
		}
	}
	if h <= 0 || h > maxIconPixels/w || binary.LittleEndian.Uint16(data[12:]) != 1 ||
		binary.LittleEndian.Uint16(data[14:]) != 32 || binary.LittleEndian.Uint32(data[16:]) != 0 {
		return nil, errors.New("not a 32-bit icon picture")
	}
	if int64(len(data)) < 40+w*h*4 {
		return nil, errors.New("the icon picture is cut short")
	}
	img := image.NewNRGBA(image.Rect(0, 0, int(w), int(h)))
	for y := int64(0); y < h; y++ {
		sy := h - 1 - y
		if topDown {
			sy = y
		}
		for x := int64(0); x < w; x++ {
			at := 40 + (sy*w+x)*4
			img.SetNRGBA(int(x), int(y), color.NRGBA{R: data[at+2], G: data[at+1], B: data[at], A: data[at+3]})
		}
	}
	return img, nil
}
