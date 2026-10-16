// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/markdown_test.go.
// MANA adaptation: parser fixture and test body; OS-normalized path assertion.
package markdown

import (
	east "github.com/yuin/goldmark/extension/ast"
	"path/filepath"
	"strings"
	"testing"
)

const markdownFixture = `---
title: hidden front matter
---
# Markdown preview

[![CI](https://example.com/ci.svg)](https://example.com) [![npm](https://example.com/npm.svg)](https://example.org)
<!-- hidden block
comment -->
Inline <!-- hidden inline -->comment<br>hard break.<br/>Again<br />Done.
![SVG logo](logo.svg)

A paragraph with **bold**, *italic*, ***both***, ~~deleted~~, ` + "`inline code`" + ` and [a link](https://example.com). Visit https://example.com.
Soft
break and a hard` + "  \n" + `break. <em>HTML stays text</em>

中文段落含 **中文粗体**、*中文斜体*、~~中文删除线~~、` + "`行内代码`" + `，以及 ~~[删除链接](https://example.com)~~。

## Lists and quotes

- Compact bullet
  - Nested compact bullet
    1. Nested compact number
- Next compact item

  Continuation paragraph.

  ~~~go
  println("continuation code")
  ~~~

1. One
2. Two
3. Three
4. Four
5. Five
6. Six
7. Seven
8. Eight
9. Nine
10. Ten
11. Eleven

1. Loose first item

2. Loose second item

- [x] Finished
- [ ] Pending
  - Nested bullet
    1. Nested number

> A quoted paragraph.
> > A nested quote.

` + "```go\npackage main\n\nfunc main() { println(\"Hello\") }\n```" + `

` + "```\nplain code\n```" + `

| Left | Center | Right |
| :--- | :---: | ---: |
| one | **two** | three |

---

![Local art](art.png)
![Remote alt](https://example.com/image.png)
![Missing alt](missing.png)

### Heading three
#### Heading four
##### Heading five
###### Heading six

<div>HTML block is displayed literally.</div>
`

func TestMarkdownBlocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "docs", "readme.md")
	blocks := parseMarkdown([]byte(markdownFixture), path, "", nil)
	kinds := map[markdownKind]int{}
	levels := map[int]bool{}
	var bold, italic, both, strike, code, link, nested, task, quote, language, table, image, raw bool
	for _, b := range blocks {
		kinds[b.kind]++
		if b.kind == markdownHeading {
			levels[b.level] = true
		}
		nested = nested || b.indent >= 3
		quote = quote || b.quote == 2
		language = language || b.language == "go"
		if b.kind == markdownTableHeader {
			table = len(b.aligns) == 3 && b.aligns[0] == east.AlignLeft && b.aligns[1] == east.AlignCenter && b.aligns[2] == east.AlignRight && b.cells[0][0].bold
		}
		for _, r := range b.runs {
			bold = bold || r.bold
			italic = italic || r.italic
			both = both || (r.bold && r.italic)
			strike = strike || r.strike
			code = code || r.code
			link = link || r.link == "https://example.com"
			task = task || b.marker == "☑" || strings.Contains(r.text, "☑")
			raw = raw || r.raw
			image = image || (r.image == "art.png" && markdownPath("", path, r.image) == filepath.Join(filepath.Dir(path), "art.png"))
		}
	}
	if len(levels) != 6 || !bold || !italic || !both || !strike || !code || !link || !nested || !task || !quote || !language || !table || !image || !raw || kinds[markdownRule] != 1 {
		t.Fatalf("conversion: levels %v, styles %v %v %v %v %v, link %v nested %v task %v quote %v language %v table %v image %v raw %v kinds %v", levels, bold, italic, both, strike, code, link, nested, task, quote, language, table, image, raw, kinds)
	}
	for _, ending := range []string{"---", "..."} {
		bs := parseMarkdown([]byte("---\ntitle: hidden\n"+ending+"\nVisible <!-- hidden\ncomment -->text<br>next<br/>last<br />end"), path, "", nil)
		if len(bs) != 1 || markdownRunsText(bs[0].runs) != "Visible text\nnext\nlast\nend" {
			t.Fatalf("front matter/comments/br: %+v", bs)
		}
	}
	if bs := parseMarkdown([]byte("---\nIntro text.\n\n---\nAfter"), path, "", nil); len(bs) != 4 {
		t.Fatalf("rules taken for front matter: %+v", bs)
	}
	badges := parseMarkdown([]byte("[![CI](https://example.com/ci)](https://example.com) [![npm](missing)](https://example.org)"), path, "", nil)
	if len(badges) != 1 || badges[0].kind != markdownParagraph || badges[0].runs[0].link == "" || !badges[0].runs[0].raw {
		t.Fatal("badges not inline muted links")
	}
	bs := parseMarkdown([]byte("99. first\n\n    continuation\n\n    ~~~\n    code\n    ~~~\n\n    > quote\n\n    - nested\n\n100. second\n\n- literal ☑ text\n- [x] task"), path, "", nil)
	if bs[0].markerWidth < 2.5 || bs[0].marker != "99." {
		t.Fatalf("ordered width: %+v", bs)
	}
	for _, b := range bs[1:5] {
		if b.offset != bs[0].markerWidth+0.5 {
			t.Fatalf("continuation indent: %+v", bs)
		}
	}
	if bs[len(bs)-2].marker != "•" || bs[len(bs)-1].marker != "☑" {
		t.Fatal("task checkbox detection")
	}
	if markdownPath("", path, "https://example.com/a.png") != "" || markdownPath("", path, "//example.com/a.png") != "" || markdownPath("", path, "/tmp/a%20b.png") != filepath.FromSlash("/tmp/a b.png") {
		t.Fatal("destination resolution")
	}
}

func markdownRunsText(runs []markdownInline) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.text)
	}
	return b.String()
}
