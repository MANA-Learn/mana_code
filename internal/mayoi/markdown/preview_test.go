package markdown

import (
	"github.com/egoist/mygo/ui"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalResourcesStayInsideWorkspace(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "README.md")
	os.WriteFile(path, []byte("# Doc"), 0600)
	img := image.NewRGBA(image.Rect(0, 0, 12, 8))
	img.Set(1, 1, color.RGBA{R: 255, A: 255})
	file, e := os.Create(filepath.Join(root, "art.png"))
	if e != nil {
		t.Fatal(e)
	}
	png.Encode(file, img)
	file.Close()
	outside := filepath.Join(t.TempDir(), "secret.png")
	os.WriteFile(outside, []byte("outside"), 0600)
	os.Mkdir(filepath.Join(root, ".git"), 0700)
	os.WriteFile(filepath.Join(root, ".git", "config"), []byte("private"), 0600)
	want, e := filepath.EvalSymlinks(filepath.Join(root, "art.png"))
	if e != nil {
		t.Fatal(e)
	}
	if p := safeDestination(root, path, "/art.png"); p != want {
		t.Fatal("root-relative image", p)
	}
	for _, dest := range []string{"https://example.com/art.png", "//example.com/a", "file:///tmp/a", "javascript:alert(1)", "data:image/png,abc", ".git/config", outside, "../secret.png"} {
		if p := safeDestination(root, path, dest); p != "" {
			t.Fatalf("unsafe destination accepted: %q => %q", dest, p)
		}
	}
	p := Parse("# Doc\n\n![art](art.png)\n\n![remote](https://example.com/a.png)\n<script>alert(1)</script>", path, root, nil, nil)
	var images, raw int
	for _, b := range p.blocks {
		if b.kind == markdownImageBlock {
			images++
		}
		for _, r := range b.runs {
			if r.raw {
				raw++
			}
		}
	}
	if images != 1 || raw < 2 {
		t.Fatal("image/HTML handling", images, raw)
	}
	next := Parse("![art](art.png)", path, root, p, nil)
	if len(next.cache.images) != 1 {
		t.Fatal("image cache missing")
	}
	if p := safeDestination(root, path, "linked.png"); p != "" {
		t.Fatal("nonexistent file accepted")
	}
	if e = os.Symlink(outside, filepath.Join(root, "linked.png")); e == nil {
		if p := safeDestination(root, path, "linked.png"); p != "" {
			t.Fatal("symlink escaped workspace")
		}
	}
	os.WriteFile(filepath.Join(root, "logo.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10"><rect width="20" height="10" fill="red"/></svg>`), 0600)
	svg := Parse("![svg](logo.svg)", path, root, nil, nil)
	if len(svg.blocks) != 1 || svg.blocks[0].kind != markdownImageBlock {
		t.Fatal("local SVG not rendered")
	}
}
func TestNativeMarkdownRendering(t *testing.T) {
	root := t.TempDir()
	p := Parse(markdownFixture, filepath.Join(root, "README.md"), root, nil, nil)
	tt := ui.NewTester(func(c *ui.Context) { p.View(c, func(string) {}) }, 1000, 800)
	tt.Frame()
	if !tt.HasText("Markdown preview") {
		t.Fatal("native heading absent")
	}
	if strings.Contains(p.Text(), "hidden front matter") || strings.Contains(p.Text(), "hidden block") {
		t.Fatal("hidden metadata/comment leaked")
	}
	if data, e := readImage(root); e == nil || data != nil {
		t.Fatal("directory accepted as image")
	}
	large := filepath.Join(root, "large.png")
	f, e := os.Create(large)
	if e != nil {
		t.Fatal(e)
	}
	f.Truncate((8 << 20) + 1)
	f.Close()
	if _, e = readImage(large); e == nil {
		t.Fatal("image size limit not enforced")
	}
}
