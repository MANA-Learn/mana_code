module mana

go 1.27.1

require (
	github.com/alecthomas/chroma/v2 v2.27.0
	github.com/egoist/mygo v0.5.5
	github.com/fsnotify/fsnotify v1.10.1
	github.com/yuin/goldmark v1.7.13
	golang.org/x/crypto v0.58.0
	golang.org/x/sys v0.49.0
	mana.local/chroma-lexers v0.0.0
)

require (
	github.com/dlclark/regexp2/v2 v2.2.1 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

// Pinned sorrycc/mygo f58e5a0d8ba9 with Windows/Linux Tab layout fixes; see UPSTREAM.md.
replace github.com/egoist/mygo => ./third_party/mygo

// Chroma v2.27.0 lexer subpackage with losslessly compressed XML; see UPSTREAM.md.
replace mana.local/chroma-lexers => ./third_party/chroma-lexers
