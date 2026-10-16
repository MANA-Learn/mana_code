// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/markdown.go.
// MANA adaptation: standalone native parser and renderer, guarded local resources.
package markdown

import (
	"cmp"
	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/egoist/mygo/ui"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"html"
	"mana/internal/mayoi/highlight"
	"mana/internal/mayoi/vfs"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type markdownInline struct {
	text, link, image               string
	bold, italic, strike, code, raw bool
	bitmap                          ui.ImageSource
	w, h                            float32
	kind                            highlight.Kind
}

type markdownKind uint8

const (
	markdownParagraph markdownKind = iota
	markdownHeading
	markdownRule
	markdownCodeBlock
	markdownHTML
	markdownImageBlock
	markdownTable
	markdownTableHeader
)

type markdownImageKey struct {
	path  string
	mtime time.Time
	size  int64
}

// markdownCache keeps the images a parse decoded and the code it
// highlighted, by language and text, for the next parse of the document,
// which drops those it no longer has.
type markdownCache struct {
	images map[markdownImageKey]markdownInline
	code   map[[2]string][]markdownInline
}

// markdownBlock is a paragraph-sized row, including its enclosing lists and quotes.
type markdownBlock struct {
	kind                 markdownKind
	offset, markerWidth  float32
	tight                bool
	level, indent, quote int
	marker, language     string
	runs                 []markdownInline
	cells                [][]markdownInline
	aligns               []east.Alignment
}

// markdownPath resolves local destinations without fetching remote resources.
// A leading / means root, as it means the repository's on GitHub, or the
// filesystem's when there is no root.
func markdownPath(root, path, dest string) string {
	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" || u.Path == "" {
		return ""
	}
	if strings.HasPrefix(u.Path, "/") || filepath.IsAbs(u.Path) {
		return filepath.Join(cmp.Or(root, "/"), filepath.FromSlash(u.Path))
	}
	return filepath.Join(filepath.Dir(path), filepath.FromSlash(u.Path))
}

// markdownFrontMatter reports whether lines, those between front matter's
// delimiters, look like YAML, so a document opening with a rule keeps the
// text up to its next rule.
func markdownFrontMatter(lines []string) bool {
	keys := false
	for _, line := range lines {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || line == "-" || strings.HasPrefix(line, "- "):
			if !keys {
				return false
			}
		default:
			key, rest, ok := strings.Cut(line, ":")
			if !ok || strings.TrimSpace(key) == "" || rest != "" && rest[0] != ' ' && rest[0] != '\t' {
				return false
			}
			keys = true
		}
	}
	return keys
}

// markdownParser parses GitHub's Markdown: goldmark's parser with the
// parts of its GFM extension that parse, without its HTML renderer, which
// the preview has no use for and would make Mayoi larger.
func markdownParser() parser.Parser {
	return parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(append(parser.DefaultInlineParsers(),
			util.Prioritized(extension.NewStrikethroughParser(), 500),
			util.Prioritized(extension.NewTaskCheckBoxParser(), 0),
			util.Prioritized(extension.NewLinkifyParser(), 999))...),
		parser.WithParagraphTransformers(append(parser.DefaultParagraphTransformers(),
			util.Prioritized(extension.NewTableParagraphTransformer(), 200))...),
		parser.WithASTTransformers(util.Prioritized(extension.NewTableASTTransformer(), 0)),
	)
}

// parseMarkdown converts the AST once, away from the UI thread.
// A parse that current reports superseded keeps the images it skipped cached.
func parseMarkdown(source []byte, path, root string, current func() bool, caches ...*markdownCache) []markdownBlock {
	c := &markdownCache{}
	if len(caches) > 0 && caches[0] != nil {
		c = caches[0]
	}
	if c.images == nil {
		c.images = map[markdownImageKey]markdownInline{}
	}
	if c.code == nil {
		c.code = map[[2]string][]markdownInline{}
	}
	cache := c.images
	used := map[markdownImageKey]bool{}
	var imagePixels int64
	usedCode := map[[2]string]bool{}
	defer func() {
		if current != nil && !current() {
			return
		}
		for k := range cache {
			if !used[k] {
				delete(cache, k)
			}
		}
		for k := range c.code {
			if !usedCode[k] {
				delete(c.code, k)
			}
		}
	}()
	// code highlights a block of code, as the last parse did if it had it.
	code := func(text, language string) []markdownInline {
		key := [2]string{language, text}
		usedCode[key] = true
		runs, ok := c.code[key]
		if !ok {
			runs = markdownCode(text, language)
			runs = runs[:len(runs):len(runs)]
			c.code[key] = runs
		}
		return runs
	}
	// Front matter is recognized only at the start, with exact delimiter lines
	// around what looks like YAML.
	if lines := strings.SplitAfter(string(source), "\n"); strings.TrimSuffix(strings.TrimSuffix(lines[0], "\n"), "\r") == "---" {
		for i := 1; i < len(lines); i++ {
			line := strings.TrimSuffix(strings.TrimSuffix(lines[i], "\n"), "\r")
			if line == "---" || line == "..." {
				if markdownFrontMatter(lines[1:i]) {
					source = []byte(strings.Join(lines[i+1:], ""))
				}
				break
			}
		}
	}

	tree := markdownParser().Parse(text.NewReader(source))
	var blocks []markdownBlock
	var inline func(ast.Node, markdownInline) []markdownInline
	inline = func(n ast.Node, style markdownInline) []markdownInline {
		var out []markdownInline
		for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
			s := style
			switch x := ch.(type) {
			case *ast.Text:
				s.text = string(x.Segment.Value(source))
				if !x.IsRaw() {
					s.text = html.UnescapeString(string(util.UnescapePunctuations([]byte(s.text))))
				}
				if x.HardLineBreak() {
					s.text += "\n"
				} else if x.SoftLineBreak() {
					s.text += " "
				}
			case *ast.String:
				s.text = string(x.Value)
			case *ast.Emphasis:
				if x.Level == 2 {
					s.bold = true
				} else {
					s.italic = true
				}
				out = append(out, inline(ch, s)...)
				continue
			case *east.Strikethrough:
				s.strike = true
				out = append(out, inline(ch, s)...)
				continue
			case *ast.CodeSpan:
				s.code = true
				out = append(out, inline(ch, s)...)
				continue
			case *ast.Link:
				s.link = string(x.Destination)
				out = append(out, inline(ch, s)...)
				continue
			case *ast.AutoLink:
				s.text, s.link = string(x.Label(source)), string(x.URL(source))
			case *ast.Image:
				s.text = string(x.Text(source))
				s.image = string(x.Destination)
				if local := safeDestination(root, path, s.image); local != "" && (current == nil || current()) {
					if info, err := vfs.Stat(local); err == nil && info.Mode().IsRegular() {
						key := markdownImageKey{local, info.ModTime(), info.Size()}
						image, ok := cache[key]
						allowed := used[key] || len(used) < 32 && imagePixels < 8_000_000
						if !ok && allowed {
							if strings.EqualFold(filepath.Ext(local), ".svg") {
								if data, err := readImage(local); err == nil {
									if svg, err := ui.ParseSVG(data); err == nil {
										image.bitmap = svg
										image.w, image.h = svg.Size()
										if !(image.w > 0 && image.h > 0 && image.w <= 4096 && image.h <= 4096 && image.w*image.h <= 4_000_000) {
											image.bitmap = nil
										}
									}
								}
							} else {
								bm, w, h, _, _ := decodeImage(local)
								image.bitmap, image.w, image.h = bm, float32(w), float32(h)
								if bm == nil {
									image.bitmap = nil
								}
							}
						}
						pixels := int64(image.w) * int64(image.h)
						if !allowed || !used[key] && imagePixels+pixels > 8_000_000 {
							image = markdownInline{}
						} else {
							if !used[key] {
								imagePixels += pixels
							}
							used[key] = true
							cache[key] = image
						}
						s.bitmap, s.w, s.h = image.bitmap, image.w, image.h
					}
				}
				if s.text == "" {
					s.text = filepath.Base(s.image)
					if s.text == "." || s.text == "" {
						s.text = "image"
					}
				}
				s.raw = s.bitmap == nil
			case *ast.RawHTML:
				s.raw = true
				s.text = markdownHTMLText(string(x.Segments.Value(source)))
				if tag := strings.ToLower(strings.TrimSpace(s.text)); tag == "<br>" || tag == "<br/>" || tag == "<br />" {
					s.text, s.raw = "\n", false
				}
			case *east.TaskCheckBox:
				s.text = "☐ "
				if x.IsChecked {
					s.text = "☑ "
				}
			default:
				out = append(out, inline(ch, s)...)
				continue
			}
			out = append(out, s)
		}
		return out
	}
	var walk func(ast.Node, int, int, string, bool, float32, float32)
	walk = func(n ast.Node, indent, quote int, marker string, tight bool, offset, markerWidth float32) {
		b := markdownBlock{indent: indent, quote: quote, marker: marker, tight: tight, offset: offset, markerWidth: markerWidth}
		switch x := n.(type) {
		case *ast.Heading:
			b.kind, b.level = markdownHeading, x.Level
			b.runs = inline(n, markdownInline{bold: true})
		case *ast.Paragraph, *ast.TextBlock:
			b.kind = markdownParagraph
			b.runs = inline(n, markdownInline{})
			if _, task := n.FirstChild().(*east.TaskCheckBox); task && marker != "" {
				b.marker = strings.TrimSpace(b.runs[0].text)
				b.runs = b.runs[1:]
			}

		case *ast.ThematicBreak:
			b.kind = markdownRule
		case *ast.FencedCodeBlock:
			b.kind, b.language = markdownCodeBlock, string(x.Language(source))
			b.runs = code(string(x.Lines().Value(source)), b.language)
		case *ast.CodeBlock:
			b.kind = markdownCodeBlock
			b.runs = code(string(x.Lines().Value(source)), "")
		case *ast.HTMLBlock:
			raw := string(x.Lines().Value(source))
			if x.HasClosure() {
				raw += string(x.ClosureLine.Value(source))
			}
			b.kind = markdownHTML
			raw = markdownHTMLText(raw)
			if strings.TrimSpace(raw) == "" {
				return
			}
			b.runs = []markdownInline{{text: raw, raw: true}}
		case *ast.Blockquote:
			for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
				walk(ch, indent, quote+1, marker, tight, offset, markerWidth)
				if marker != "" {
					offset += markerWidth + 0.5
					markerWidth = 0
				}
				marker = ""
			}
			return
		case *ast.List:
			i := x.Start
			width := float32(1.5)
			if x.IsOrdered() {
				width = max(width, float32(len(strconv.Itoa(x.Start+x.ChildCount()-1))+1)*0.65)
			}
			if marker != "" {
				offset += markerWidth + 0.5
			}
			for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
				m := "•"
				if x.IsOrdered() {
					m = strconv.Itoa(i) + "."
					i++
				}
				walk(ch, indent+1, quote, m, x.IsTight, offset, width)
			}
			return
		case *east.Table:
			for row := n.FirstChild(); row != nil; row = row.NextSibling() {
				rb := b
				rb.kind = markdownTable
				rb.aligns = x.Alignments
				_, head := row.(*east.TableHeader)
				if head {
					rb.kind = markdownTableHeader
				}
				for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
					rb.cells = append(rb.cells, inline(cell, markdownInline{bold: head}))
				}
				blocks = append(blocks, rb)
			}
			return
		default:
			for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
				walk(ch, indent, quote, marker, tight, offset, markerWidth)
				if marker != "" {
					offset += markerWidth + 0.5
					markerWidth = 0
				}
				marker = ""
			}
			return
		}
		// Decoded images get their own rows so that paragraphs retain native text wrapping.
		if b.kind == markdownParagraph || b.kind == markdownHeading {
			runs := b.runs
			b.runs = nil
			for _, r := range runs {
				if r.bitmap != nil {
					if markdownHasText(b.runs) {
						blocks = append(blocks, b)
						b.runs = nil
						if b.marker != "" {
							b.offset += b.markerWidth + 0.5
						}
						b.markerWidth = 0
						b.marker = ""
					}
					ib := b
					ib.kind = markdownImageBlock
					ib.runs = []markdownInline{r}
					blocks = append(blocks, ib)
					if b.marker != "" {
						b.offset += b.markerWidth + 0.5
					}
					b.markerWidth = 0
					b.marker = ""
				} else {
					b.runs = append(b.runs, r)
				}
			}
			if !markdownHasText(b.runs) {
				return
			}
		}
		blocks = append(blocks, b)
	}
	walk(tree, 0, 0, "", false, 0, 0)
	return blocks
}

// HTML comments may span lines; other HTML remains literal.
func markdownHTMLText(s string) string {
	for {
		start := strings.Index(s, "<!--")
		if start < 0 {
			return s
		}
		end := strings.Index(s[start+4:], "-->")
		if end < 0 {
			return s[:start]
		}
		s = s[:start] + s[start+4+end+3:]
	}
}

// Soft breaks between standalone images must not become empty paragraph rows.
func markdownHasText(runs []markdownInline) bool {
	for _, r := range runs {
		if strings.TrimSpace(r.text) != "" {
			return true
		}
	}
	return false
}

func markdownCode(code, language string) []markdownInline {
	var out []markdownInline
	var lines []highlight.Line
	if language != "" {
		lexer := lexers.Get(language)
		if lexer != nil {
			lexer = chroma.Coalesce(lexer)
		}
		lines = highlight.Lex(lexer, strings.TrimSuffix(code, "\n"))
	} else {
		return []markdownInline{{text: strings.TrimSuffix(code, "\n"), code: true}}
	}
	for i, line := range lines {
		rs := []rune(line.Text)
		at := 0
		for _, tok := range line.Tokens {
			if tok.Start > at {
				out = append(out, markdownInline{text: string(rs[at:tok.Start]), code: true})
			}
			out = append(out, markdownInline{text: string(rs[tok.Start:tok.End]), code: true, kind: tok.Kind})
			at = tok.End
		}
		tail := string(rs[at:])
		if i < len(lines)-1 {
			tail += "\n"
		}
		out = append(out, markdownInline{text: tail, code: true})
	}
	return out
}
