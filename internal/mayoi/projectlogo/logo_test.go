// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pure project icon tests and fixtures extracted from pinned Mayoi
// cmd/mayoi/projects_test.go; PNG fixture from viewer_test.go.
package projectlogo

import (
	"bytes"
	"encoding/binary"
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindProjectLogo(t *testing.T) {
	write := func(dir, rel string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	empty := t.TempDir()
	if got := findProjectLogo(empty); got != "" {
		t.Errorf("empty folder: %q", got)
	}
	dir := t.TempDir()
	write(dir, "public/logo.png")
	write(dir, "src/assets/logo.svg")
	if got, want := findProjectLogo(dir), filepath.Join(dir, "public", "logo.png"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	write(dir, "favicon.svg")
	if got, want := findProjectLogo(dir), filepath.Join(dir, "favicon.svg"); got != want {
		t.Errorf("root first: got %q, want %q", got, want)
	}
}

// extractIconHref takes the icon a source declares: link tags in any
// attribute order, or icon metadata, skipping data URIs and remote URLs.
func TestExtractIconHref(t *testing.T) {
	for source, want := range map[string]string{
		`<link rel="icon" href="/brand/mark.svg">`:                             "/brand/mark.svg",
		`<link href="icons/a.png?v=2" rel="shortcut icon">`:                    "icons/a.png",
		`<link REL='APPLE-TOUCH-ICON' HREF='/apple.png'>`:                      "/apple.png",
		`<link rel="stylesheet" href="app.css"><link rel="icon" href="f.svg">`: "f.svg",
		`{ rel: "icon", href: "/icons/root.png" }`:                             "/icons/root.png",
		`{ rel: "icon", url: "/images/icons/favicon-v2.ico" }`:                 "/images/icons/favicon-v2.ico",
		`icons: { icon: "/icon.png", apple: "/apple.png" }`:                    "/icon.png",
		`export const m = { apple: "/ap.png" }`:                                "/ap.png",
		`<link data-href="/wrong.png" href="/r.png" rel="icon">`:               "/r.png",
		`<link rel="icon" href="./site.png">`:                                  "site.png",
		`<link rel="mask-icon" href="m.svg">`:                                  "",
		`<link rel="icon" href="../up.png">`:                                   "",
		`<link rel="icon" href="//host/x.png">`:                                "",
		`<link rel="icon" href="data:image/svg+xml,xxx">`:                      "",
		`<link rel="icon" href="https://example.com/f.png">`:                   "",
		`<link rel="stylesheet" href="app.css">`:                               "",
		`no links here`:                                                        "",
	} {
		if got := extractIconHref(source); got != want {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
}

// resolveIconHref looks in public/ first for a leading slash, as it names
// the static folder, and beside the source first for a relative href.
func TestResolveIconHref(t *testing.T) {
	for _, c := range []struct {
		href, base string
		want       []string
	}{
		{"/brand/mark.svg", "", []string{"public/brand/mark.svg", "brand/mark.svg"}},
		{"/brand/mark.svg", "site", []string{"public/brand/mark.svg", "brand/mark.svg", "site/brand/mark.svg"}},
		{"icon.png", "", []string{"icon.png", "public/icon.png"}},
		{"icon.png", "site", []string{"site/icon.png", "public/icon.png", "icon.png"}},
		{"./icon.png", "public", []string{"public/icon.png", "icon.png"}},
	} {
		if got := resolveIconHref(c.href, c.base); !slices.Equal(got, c.want) {
			t.Errorf("%q in %q: got %q, want %q", c.href, c.base, got, c.want)
		}
	}
	if resolveIconHref("data:image/png,xxx", "") != nil {
		t.Error("a data URI resolves")
	}
}

// A site of its own in site/ declares its icon beside its page, as
// Tiller's does.
func TestLoadProjectLogoFromSite(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "site", "index.html"), []byte(`<link rel="icon" type="image/png" href="icon.png">`))
	if loadProjectLogo(dir) != nil {
		t.Fatal("a logo without its file")
	}
	writeFile(t, filepath.Join(dir, "site", "icon.png"), pngBytes(t, 16, 16))
	if got := findIconFromSource(dir); got != filepath.Join(dir, "site", "icon.png") {
		t.Errorf("got %q, want site/icon.png", got)
	}
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from the icon site/index.html declares")
	}
}

// A mygo app's icon is the one its configuration names, else
// resources/icon.png, as mygo takes it.
func TestFindMygoIcon(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "resources", "icon.png"), pngBytes(t, 16, 16))
	if findMygoIcon(dir) != "" {
		t.Error("an icon of a folder that is not a mygo app")
	}
	writeFile(t, filepath.Join(dir, "mygo.json"), []byte(`{"name": "App"}`))
	if got, want := findMygoIcon(dir), filepath.Join(dir, "resources", "icon.png"); got != want {
		t.Errorf("default: got %q, want %q", got, want)
	}
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from resources/icon.png")
	}
	writeFile(t, filepath.Join(dir, "art", "app.png"), pngBytes(t, 16, 16))
	writeFile(t, filepath.Join(dir, "mygo.json"), []byte(`{"name": "App", "icon": "art/app.png"}`))
	if got, want := findMygoIcon(dir), filepath.Join(dir, "art", "app.png"); got != want {
		t.Errorf("named: got %q, want %q", got, want)
	}
	writeFile(t, filepath.Join(dir, "mygo.json"), []byte(`{"icon": "../outside.png"}`))
	if got, want := findMygoIcon(dir), filepath.Join(dir, "resources", "icon.png"); got != want {
		t.Errorf("outside the project: got %q, want %q", got, want)
	}
	ts := t.TempDir()
	writeFile(t, filepath.Join(ts, "brand", "icon.png"), pngBytes(t, 16, 16))
	writeFile(t, filepath.Join(ts, "mygo.config.ts"), []byte("export default defineConfig({\n  name: \"App\",\n  icon: \"brand/icon.png\",\n})\n"))
	if got, want := findMygoIcon(ts), filepath.Join(ts, "brand", "icon.png"); got != want {
		t.Errorf("mygo.config.ts: got %q, want %q", got, want)
	}
}

// A macOS app's .icns in its resources decodes, at its PNG entry nearest
// the rail's size.
func TestLoadProjectLogoICNS(t *testing.T) {
	dir := t.TempDir()
	icns := filepath.Join(dir, "app", "Resources", "App.icns")
	writeFile(t, icns, icnsBytes(t, map[string][]byte{
		"ic04": []byte("ARGB not a png"),
		"ic11": pngBytes(t, 32, 32),
		"ic07": pngBytes(t, 128, 128),
		"ic10": pngBytes(t, 1024, 1024),
	}))
	if got := findNativeIcons(dir); !slices.Equal(got, []string{icns}) {
		t.Errorf("got %q, want %q", got, icns)
	}
	bm, ok := loadProjectLogo(dir).(*ui.Bitmap)
	if !ok {
		t.Fatal("no logo from the .icns")
	}
	if w, h := bm.Size(); w != logoSide || h != logoSide {
		t.Errorf("logo is %dx%d, want %dx%d", w, h, logoSide, logoSide)
	}
	img, err := decodeICNS(icnsBytes(t, map[string][]byte{"ic11": pngBytes(t, 32, 32), "ic12": pngBytes(t, 64, 64)}))
	if err != nil {
		t.Fatal(err)
	}
	if w := img.Bounds().Dx(); w != 64 {
		t.Errorf("small entries: took %d, want the largest, 64", w)
	}
	for _, data := range [][]byte{
		[]byte("not an icns"),
		icnsBytes(t, map[string][]byte{"ic04": []byte("ARGB")}),
		append([]byte("icns\x00\x00\x00\x10ic07\xff\xff\xff\xff"), pngBytes(t, 8, 8)...),
	} {
		if _, err := decodeICNS(data); err == nil {
			t.Errorf("%q decoded", data[:min(len(data), 16)])
		}
	}
}

// An Xcode project's AppIcon set is found in a top-level folder's asset
// catalog, its picture nearest the rail's size first.
func TestFindNativeIconsAppIconSet(t *testing.T) {
	dir := t.TempDir()
	set := filepath.Join(dir, "MyApp", "Assets.xcassets", "AppIcon.appiconset")
	writeFile(t, filepath.Join(set, "Contents.json"), []byte(`{"images": [
		{"filename": "16.png", "idiom": "mac", "scale": "1x", "size": "16x16"},
		{"filename": "32@2x.png", "idiom": "mac", "scale": "2x", "size": "32x32"},
		{"filename": "128.png", "idiom": "mac", "scale": "1x", "size": "128x128"},
		{"filename": "512@2x.png", "idiom": "mac", "scale": "2x", "size": "512x512"},
		{"filename": "../escape.png", "idiom": "mac", "scale": "1x", "size": "1024x1024"},
		{"idiom": "mac", "scale": "1x", "size": "256x256"}
	]}`))
	for _, name := range []string{"16.png", "32@2x.png", "128.png", "512@2x.png"} {
		writeFile(t, filepath.Join(set, name), pngBytes(t, 16, 16))
	}
	other := filepath.Join(dir, "MyApp", "Assets.xcassets", "AccentColor.colorset")
	writeFile(t, filepath.Join(other, "Contents.json"), []byte(`{}`))
	// Dependencies are not looked in.
	writeFile(t, filepath.Join(dir, "node_modules", "x", "Assets.xcassets", "AppIcon.appiconset", "Contents.json"), []byte(`{}`))
	want := []string{"128.png", "512@2x.png", "32@2x.png", "16.png"}
	for i, name := range want {
		want[i] = filepath.Join(set, name)
	}
	if got := findNativeIcons(dir); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from the AppIcon set")
	}
}

// The well-known files come before a mygo app's icon, which comes before
// the icon a source declares, which comes before a native one.
func TestLoadProjectLogoOrder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "Resources", "App.icns"), icnsBytes(t, map[string][]byte{"ic07": pngBytes(t, 128, 128)}))
	writeFile(t, filepath.Join(dir, "site", "index.html"), []byte(`<link rel="icon" href="icon.png">`))
	writeFile(t, filepath.Join(dir, "site", "icon.png"), pngBytes(t, 20, 20))
	writeFile(t, filepath.Join(dir, "mygo.json"), []byte(`{}`))
	writeFile(t, filepath.Join(dir, "resources", "icon.png"), pngBytes(t, 30, 30))
	writeFile(t, filepath.Join(dir, "logo.png"), pngBytes(t, 40, 40))
	side := func() int {
		bm, ok := loadProjectLogo(dir).(*ui.Bitmap)
		if !ok {
			t.Fatal("no logo")
		}
		w, _ := bm.Size()
		return w
	}
	for _, c := range []struct {
		remove string
		want   int
	}{{"", 40}, {"logo.png", 30}, {"mygo.json", 20}, {"site", logoSide}} {
		if c.remove != "" {
			if err := os.RemoveAll(filepath.Join(dir, c.remove)); err != nil {
				t.Fatal(err)
			}
		}
		if got := side(); got != c.want {
			t.Errorf("without %q: a logo %d wide, want %d", c.remove, got, c.want)
		}
	}
}

// writeFile writes data at path, making its folders.
func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// icnsBytes encodes an icns of entries, by type, in the order of their
// types.
func icnsBytes(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var body bytes.Buffer
	for _, typ := range slices.Sorted(maps.Keys(entries)) {
		body.WriteString(typ)
		binary.Write(&body, binary.BigEndian, uint32(8+len(entries[typ])))
		body.Write(entries[typ])
	}
	var b bytes.Buffer
	b.WriteString("icns")
	binary.Write(&b, binary.BigEndian, uint32(8+body.Len()))
	b.Write(body.Bytes())
	return b.Bytes()
}

// An icon no candidate names is found through the sources declaring it.
func TestLoadProjectLogoFromSource(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "index.html")
	if err := os.WriteFile(p, []byte(`<link rel="icon" href="/brand/mark.svg">`), 0o644); err != nil {
		t.Fatal(err)
	}
	if findProjectLogo(dir) != "" {
		t.Fatal("a declared icon is a candidate")
	}
	if loadProjectLogo(dir) != nil {
		t.Fatal("a logo without its file")
	}
	mark := filepath.Join(dir, "public", "brand", "mark.svg")
	if err := os.MkdirAll(filepath.Dir(mark), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mark, []byte(testSVG), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from the declared icon")
	}
}

// An icon in a non-standard folder is found through Next.js metadata in
// app/layout.tsx.
func TestLoadProjectLogoFromLayout(t *testing.T) {
	dir := t.TempDir()
	layout := filepath.Join(dir, "app", "layout.tsx")
	if err := os.MkdirAll(filepath.Dir(layout), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout, []byte("export const metadata = {\n  icons: {\n    icon: [\n      {\n        rel: \"icon\",\n        type: \"image/x-icon\",\n        url: \"/images/icons/favicon-v2.ico\",\n      },\n    ],\n    apple: \"/images/icons/apple-touch-icon-v2.webp\",\n  },\n};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(dir) != nil {
		t.Fatal("a logo without its file")
	}
	icons := filepath.Join(dir, "public", "images", "icons", "favicon-v2.ico")
	if err := os.MkdirAll(filepath.Dir(icons), 0o755); err != nil {
		t.Fatal(err)
	}
	writeICO(t, icons, pngBytes(t, 16, 16))
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from the metadata-declared icon")
	}
}

// An apple-only declaration resolves through its own key.
func TestLoadProjectLogoFromApple(t *testing.T) {
	dir := t.TempDir()
	layout := filepath.Join(dir, "app", "layout.tsx")
	if err := os.MkdirAll(filepath.Dir(layout), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout, []byte("export const metadata = {\n  icons: {\n    apple: \"/icons/ap.png\",\n  },\n};\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	icon := filepath.Join(dir, "public", "icons", "ap.png")
	if err := os.MkdirAll(filepath.Dir(icon), 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, icon, 16, 16)
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from the apple declaration")
	}
}

// The Next.js file convention under src/app/ resolves: icon.ico,
// apple-icon.png.
func TestFindProjectLogoSrcApp(t *testing.T) {
	dir := t.TempDir()
	icon := filepath.Join(dir, "src", "app", "icon.ico")
	if err := os.MkdirAll(filepath.Dir(icon), 0o755); err != nil {
		t.Fatal(err)
	}
	writeICO(t, icon, pngBytes(t, 16, 16))
	if got := findProjectLogo(dir); got != icon {
		t.Errorf("got %q, want %q", got, icon)
	}
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from src/app/icon.ico")
	}
	apple := filepath.Join(dir, "src", "app", "apple-icon.png")
	if err := os.MkdirAll(filepath.Dir(apple), 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, apple, 16, 16)
	if err := os.Remove(icon); err != nil {
		t.Fatal(err)
	}
	if got := findProjectLogo(dir); got != apple {
		t.Errorf("got %q, want %q", got, apple)
	}
}

// loadProjectLogo decodes a project's png or svg logo, and takes nothing
// for a broken file.
func TestLoadProjectLogo(t *testing.T) {
	dir := t.TempDir()
	logo := filepath.Join(dir, "public", "logo.png")
	if err := os.MkdirAll(filepath.Dir(logo), 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, logo, 32, 32)
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from public/logo.png")
	}
	svg := t.TempDir()
	p := filepath.Join(svg, "public", "favicon.svg")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(testSVG), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(svg) == nil {
		t.Error("no logo from public/favicon.svg")
	}
	broken := t.TempDir()
	bp := filepath.Join(broken, "public", "logo.png")
	if err := os.MkdirAll(filepath.Dir(bp), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bp, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(broken) != nil {
		t.Error("a logo from a broken png")
	}
}

// A large logo is kept no larger than the rail needs, its shape kept.
func TestLoadProjectLogoScalesDown(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, filepath.Join(dir, "logo.png"), 1024, 512)
	bm, ok := loadProjectLogo(dir).(*ui.Bitmap)
	if !ok {
		t.Fatal("no bitmap from logo.png")
	}
	if w, h := bm.Size(); w != logoSide || h != logoSide/2 {
		t.Errorf("logo is %dx%d, want %dx%d", w, h, logoSide, logoSide/2)
	}
}

// A favicon.ico decodes: its PNG entry, or its 32-bit BMP one.
func TestLoadProjectLogoICO(t *testing.T) {
	dir := t.TempDir()
	ico := filepath.Join(dir, "favicon.ico")
	writeICO(t, ico, pngBytes(t, 16, 16))
	if loadProjectLogo(dir) == nil {
		t.Error("no logo from favicon.ico with a PNG entry")
	}
	bmp := t.TempDir()
	writeICOBMP(t, filepath.Join(bmp, "favicon.ico"))
	if loadProjectLogo(bmp) == nil {
		t.Error("no logo from favicon.ico with a BMP entry")
	}
	if err := os.WriteFile(filepath.Join(bmp, "favicon.ico"), []byte("not an ico"), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(bmp) != nil {
		t.Error("a logo from a broken ico")
	}
}

func TestDecodeICO(t *testing.T) {
	// Top-left red, top-right green, bottom-left blue, bottom-right white.
	want := []color.NRGBA{
		{0xff, 0, 0, 0xff}, {0, 0xff, 0, 0xff},
		{0, 0, 0xff, 0xff}, {0xff, 0xff, 0xff, 0xff},
	}
	dir := t.TempDir()
	bottom := filepath.Join(dir, "bottom.ico")
	writeICOBMP(t, bottom)
	if got := icoPixels(t, bottom); !slices.Equal(got, want) {
		t.Errorf("bottom-up: %v", got)
	}
	for _, doubled := range []bool{false, true} {
		top := filepath.Join(dir, "top.ico")
		writeICOTopDown(t, top, doubled)
		if got := icoPixels(t, top); !slices.Equal(got, want) {
			t.Errorf("top-down doubled=%v: %v", doubled, got)
		}
		os.Remove(top)
	}
	fallback := filepath.Join(dir, "fallback.ico")
	writeICOFallback(t, fallback, pngBytes(t, 16, 16))
	data, err := os.ReadFile(fallback)
	if err != nil {
		t.Fatal(err)
	}
	img, err := decodeICO(data)
	if err != nil {
		t.Fatalf("no fallback: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 16 || b.Dy() != 16 {
		t.Errorf("fallback size %v, want 16×16", b)
	}
}

// A lying DIB header errors instead of panicking or allocating.
func TestDecodeDIBLyingHeader(t *testing.T) {
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint32(40))
	binary.Write(&b, binary.LittleEndian, int32(0x7fffffff))
	binary.Write(&b, binary.LittleEndian, int32(-2147483648))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(32))
	binary.Write(&b, binary.LittleEndian, uint32(0))
	if _, err := decodeDIB(b.Bytes()); err == nil {
		t.Error("no error for a lying header")
	}
	// A PNG entry lying about 8000×8000 is skipped, not decoded.
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, uint16(0))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	ico.Write([]byte{32, 32, 0, 0})
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(32))
	ihdr := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 25)...)
	binary.BigEndian.PutUint32(ihdr[16:20], 8000)
	binary.BigEndian.PutUint32(ihdr[20:24], 8000)
	binary.Write(&ico, binary.LittleEndian, uint32(len(ihdr)))
	binary.Write(&ico, binary.LittleEndian, uint32(6+16))
	ico.Write(ihdr)
	if _, err := decodeICO(ico.Bytes()); err == nil {
		t.Error("a bomb PNG entry decoded")
	}
}

// pngBytes encodes a w×h red png.
func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{0xff, 0, 0, 0xff})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// writeICO writes an ico of one entry holding data.
func writeICO(t *testing.T, path string, data []byte) {
	t.Helper()
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint16(0))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	b.Write([]byte{32, 32, 0, 0})
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(32))
	binary.Write(&b, binary.LittleEndian, uint32(len(data)))
	binary.Write(&b, binary.LittleEndian, uint32(6+16))
	b.Write(data)
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// writeICOBMP writes an ico of one 2×2 32-bit BMP entry.
func writeICOBMP(t *testing.T, path string) {
	t.Helper()
	var dib bytes.Buffer
	binary.Write(&dib, binary.LittleEndian, uint32(40))
	binary.Write(&dib, binary.LittleEndian, int32(2))
	binary.Write(&dib, binary.LittleEndian, int32(4))
	binary.Write(&dib, binary.LittleEndian, uint16(1))
	binary.Write(&dib, binary.LittleEndian, uint16(32))
	binary.Write(&dib, binary.LittleEndian, uint32(0))
	dib.Write(make([]byte, 20))
	// Bottom row first: blue, white / red, green.
	dib.Write([]byte{0xff, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff})
	dib.Write([]byte{0, 0, 0xff, 0xff, 0, 0xff, 0, 0xff})
	writeICO(t, path, dib.Bytes())
}

// writeICOTopDown writes an ico of one 2×2 top-down BMP entry, the height
// doubled or not.
func writeICOTopDown(t *testing.T, path string, doubled bool) {
	t.Helper()
	var dib bytes.Buffer
	binary.Write(&dib, binary.LittleEndian, uint32(40))
	binary.Write(&dib, binary.LittleEndian, int32(2))
	if doubled {
		binary.Write(&dib, binary.LittleEndian, int32(-4))
	} else {
		binary.Write(&dib, binary.LittleEndian, int32(-2))
	}
	binary.Write(&dib, binary.LittleEndian, uint16(1))
	binary.Write(&dib, binary.LittleEndian, uint16(32))
	binary.Write(&dib, binary.LittleEndian, uint32(0))
	dib.Write(make([]byte, 20))
	// Top row first: red, green / blue, white.
	dib.Write([]byte{0, 0, 0xff, 0xff, 0, 0xff, 0, 0xff})
	dib.Write([]byte{0xff, 0, 0, 0xff, 0xff, 0xff, 0xff, 0xff})
	writeICO(t, path, dib.Bytes())
}

// writeICOFallback writes an ico whose larger entry is truncated PNG and
// whose smaller one decodes.
func writeICOFallback(t *testing.T, path string, good []byte) {
	t.Helper()
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, uint16(0))
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(2))
	bad := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 2048)...)
	b.Write([]byte{32, 32, 0, 0})
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(32))
	binary.Write(&b, binary.LittleEndian, uint32(len(bad)))
	binary.Write(&b, binary.LittleEndian, uint32(6+32))
	b.Write([]byte{16, 16, 0, 0})
	binary.Write(&b, binary.LittleEndian, uint16(1))
	binary.Write(&b, binary.LittleEndian, uint16(32))
	binary.Write(&b, binary.LittleEndian, uint32(len(good)))
	binary.Write(&b, binary.LittleEndian, uint32(6+32+len(bad)))
	b.Write(bad)
	b.Write(good)
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// icoPixels decodes path and returns its pixels row by row.
func icoPixels(t *testing.T, path string) []color.NRGBA {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := decodeICO(data)
	if err != nil {
		t.Fatal(err)
	}
	var out []color.NRGBA
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			r, g, b, a := img.At(x, y).RGBA()
			out = append(out, color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)})
		}
	}
	return out
}

// A logo that does not decode leaves the next candidate to try.
func TestLoadProjectLogoSkipsBroken(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "favicon.svg"), []byte("not an svg"), 0o644); err != nil {
		t.Fatal(err)
	}
	if loadProjectLogo(dir) != nil {
		t.Fatal("a logo from a broken svg")
	}
	writePNG(t, filepath.Join(dir, "favicon.png"), 16, 16)
	if loadProjectLogo(dir) == nil {
		t.Error("the png after a broken svg is not tried")
	}
}
func writePNG(t testing.TB, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w / 2 {
			img.Set(x, y, color.NRGBA{200, 60, 40, 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32" viewBox="0 0 64 32"><rect width="64" height="32" fill="#36c"/></svg>
`
