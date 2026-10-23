package editor

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/gitmarks"
	"mana/internal/mayoi/highlight"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/theme"
	"mana/internal/mayoi/vfs"
	"mana/internal/physicalpath"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Document exposes the extracted Mayoi editing core to the MANA shell.
// All methods except ReadDisk and WriteSave are called on the UI thread.
type Document struct {
	*editor
	*documentState
	viewClosed         bool
	reviewHints        []ReviewHint
	onReviewHint       func(string)
	onAddReview        func()
	keyRoute           func(*Document, ui.InputEvent) bool
	keysBlocked        func() bool
	onViewChange       func()
	lastLayout         settings.Tab
	wrapOverride       *bool
	wrapGeneration     int
	blameProvider      func(*Document, int, uint64, bool) string
	peekChange         *int
	onStageChange      func(*Document, linediff.Hunk)
	stageChangeAllowed func(*Document) bool
}

// File identity and IO state belong to the buffer, while cursor/scroll,
// decorations and key routing belong to each Mayoi editor view.
type documentState struct {
	Root                      string
	Conflict, Missing, Saving bool
	primary                   *Document
	closed                    bool
	changes                   gitmarks.Marks
	scopePath                 string
	scopeRoot                 string
	scopeErr                  error
}

// ReviewHint is supplied by the application; rendering never scans files.
type ReviewHint struct {
	ID, Text string
	From, To int
}

// SetBlameProvider supplies asynchronous, cached application metadata. The
// callback must never perform IO: View calls it on the UI thread.
func (d *Document) SetBlameProvider(provider func(*Document, int, uint64, bool) string) {
	d.blameProvider = provider
}

func (d *Document) SetReviewHints(hints []ReviewHint, open func(string), add func()) {
	d.reviewHints, d.onReviewHint, d.onAddReview = hints, open, add
}

type SaveRequest struct {
	Root, Path   string
	Data         []byte
	Expected     [32]byte
	Snapshot     ui.TextSnapshot
	CRLF         bool
	expectedPath string
}

func (d *Document) SetReadOnly(value bool) { d.readOnly = value }

func (d *Document) SetKeyRouting(route func(*Document, ui.InputEvent) bool, blocked func() bool) {
	d.keyRoute, d.keysBlocked = route, blocked
}
func (d *Document) Focused(c *ui.Context) bool { return d.vscroll.Focused(c) }
func (d *Document) ReadOnly() bool             { return d.locked() }
func (d *Document) InsertText(text string) bool {
	if d.locked() || text == "" {
		return false
	}
	lo, hi := min(d.sel[0], d.sel[1]), max(d.sel[0], d.sel[1])
	at := lo + utf8.RuneCountInString(text)
	d.edit([2]int{at, at}, textEdit{lo, hi, text})
	return true
}

func DefaultFont() string { return codeFont() }
func (d *Document) Configure(p settings.Prefs, pal *theme.Palette) {
	if p.FontSize == 0 {
		p = settings.Default().Prefs
		p.FontFamily = codeFont()
	}
	if d.wrapOverride != nil {
		p.WordWrap = *d.wrapOverride
	}
	if !d.font.is(p) {
		d.font = newFontMetrics(p)
		d.widest = 0
	}
	d.style, d.pal = p, pal
}

func Open(root, path string, notify func()) (*Document, error) {
	actualRoot, actual, e := validateDocumentPath(root, path)
	if e != nil {
		return nil, e
	}
	d, e := readDocument(0, actual, notify)
	if e != nil {
		return nil, e
	}
	d.path = path // UI/layout identity is distinct from the validated IO target.
	state := &documentState{Root: root}
	if !remote.Is(root) {
		state.scopePath = actual
		state.scopeRoot = actualRoot
	}
	view := &Document{editor: newEditor(d), documentState: state}
	view.primary = view
	return view, nil
}

// NewUntitled reuses Mayoi's in-memory document/editor, with no disk identity.
func NewUntitled(root, title string, notify func()) *Document {
	d := newDocument(0, "", "", highlight.New(nil, notify))
	d.title, d.notify = title, notify
	view := &Document{editor: newEditor(d), documentState: &documentState{Root: root}}
	view.primary = view
	return view
}

func (d *Document) Untitled() bool { return d.path == "" }
func (d *Document) Name() string   { return d.name() }
func (d *Document) Key() string {
	if d.Untitled() {
		return d.title
	}
	return d.path
}
func ValidatePath(root, path string) (string, error) {
	_, actual, err := validateDocumentPath(root, path)
	return actual, err
}

// Capture both identities from the same validation, including workspaces
// containing an ordinary directory alias. Do not infer the root from a file.
func validateDocumentPath(root, path string) (string, string, error) {
	if remote.Is(root) {
		actual, err := vfs.ResolveUnder(root, path, false)
		return "", actual, err
	}
	realRoot, e := physicalpath.Resolve(root)
	if e != nil {
		return "", "", e
	}
	real, e := physicalpath.Resolve(path)
	if e != nil {
		return "", "", e
	}
	rel, e := filepath.Rel(realRoot, real)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", "", errors.New("file is outside the current workspace")
	}
	for _, p := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(p, ".git") {
			return "", "", errors.New("Git metadata is not editable here")
		}
	}
	info, e := os.Lstat(path)
	if e != nil {
		return "", "", e
	}
	if !info.Mode().IsRegular() {
		return "", "", errors.New("only regular files can be edited")
	}
	return realRoot, real, nil
}
func ReadDisk(root, path string, expectedPath ...string) ([]byte, error) {
	actual, e := ValidatePath(root, path)
	if e != nil {
		return nil, e
	}
	if len(expectedPath) > 0 && expectedPath[0] != "" && !sameDiskPath(actual, expectedPath[0]) {
		return nil, errors.New("file location changed; original buffer preserved")
	}
	info, e := vfs.Stat(actual)
	if e != nil {
		return nil, e
	}
	if info.Size() > maxOpenBytes {
		return nil, errors.New("file is too large to open")
	}
	return vfs.ReadFileLimit(actual, maxOpenBytes)
}
func sameDiskPath(a, b string) bool {
	if filepath.Separator == '\\' {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// DiskPath is the local physical identity captured on open/relocate. Capture it
// on the UI thread before scheduling ReadDisk; remote IO uses its own guards.
func (d *Document) DiskPath() string          { return d.scopePath }
func (d *Document) DiskRoot() string          { return d.scopeRoot }
func (d *Document) Path() string              { return d.path }
func (d *Document) Text() string              { return d.buf.String() }
func (d *Document) Version() uint64           { return d.buf.Version() }
func (d *Document) UsesCRLF() bool            { return d.crlf }
func (d *Document) DiskFingerprint() [32]byte { return d.diskHash }
func (d *Document) Dirty() bool               { return d.dirty() }
func (d *Document) Close() {
	if d.closed {
		return
	}
	d.closed = true
	d.changes.Close()
	d.views = nil
	d.typist = nil
	if d.hl != nil {
		d.hl.Close()
	}
}
func (d *Document) Focus() {
	if d.ViewClosed() {
		return
	}
	d.takeTypingView()
	for _, v := range d.views {
		v.focusNext = false
		v.vscroll.CancelFocus()
	}
	d.focusNext = true
	d.resync = true
}
func (d *Document) Select(start, end int) { d.selectRange(start, end, true); d.Focus() }
func (d *Document) SetText(text string)   { d.edit(d.sel, textEdit{0, d.buf.Len(), text}) }
func (d *Document) Undo() bool            { return d.undo() }
func (d *Document) Redo() bool            { return d.redo() }
func (d *Document) GoTo(line, col int) {
	snap := d.buf.Snapshot()
	line = min(max(line-1, 0), snap.LineCount()-1)
	s, e := snap.LineRange(line)
	at := min(s+max(col-1, 0), e)
	d.selectRange(at, at, true)
	d.Focus()
}
func (d *Document) PrepareSave() (SaveRequest, error) {
	if d.Untitled() {
		return SaveRequest{}, errors.New("choose a path with Save As before saving")
	}
	if d.Conflict || d.Missing {
		return SaveRequest{}, errors.New("file changed on disk; reload or resolve the conflict before saving")
	}
	if d.scopeErr != nil {
		return SaveRequest{}, d.scopeErr
	}
	d.observe()
	snap, data := d.encode()
	return SaveRequest{Root: d.Root, Path: d.path, Data: data, Expected: d.diskHash, Snapshot: snap, CRLF: d.crlf, expectedPath: d.scopePath}, nil
}

// ExportSave permits rescuing a conflicted buffer to a new, exclusive path.
// The caller validates the destination and only marks Saved after a full write.
func (d *Document) ExportSave() SaveRequest {
	d.observe()
	snap, data := d.encode()
	return SaveRequest{Root: d.Root, Path: d.path, Data: data, Expected: d.diskHash, Snapshot: snap, CRLF: d.crlf}
}

// Relocate runs on the UI thread after a validated filesystem rename/save-as.
func (d *Document) Relocate(root, path string) {
	if d.path != path {
		d.changes.HeadMoved()
		d.peekChange = nil
		if d.hl != nil {
			d.hl.Close()
		}
		d.hl = highlight.New(highlight.Lexer(path), d.notify)
	}
	d.Root, d.path = root, path
	d.scopeRoot, d.scopePath, d.scopeErr = "", "", nil
	if !remote.Is(root) {
		d.scopeRoot, d.scopePath, d.scopeErr = validateDocumentPath(root, path)
	}
	d.Missing, d.Conflict = false, false
	d.Focus()
}
func WriteSave(r SaveRequest) error {
	if c, rp, ok := remote.Lookup(r.Path); ok {
		if _, e := ValidatePath(r.Root, r.Path); e != nil {
			return e
		}
		info, data, e := c.ReadFileInfo(rp, maxOpenBytes)
		if e != nil {
			return e
		}
		if sha256.Sum256(data) != r.Expected {
			return errors.New("remote file changed; save refused")
		}
		_, e = c.WriteFileIf(rp, r.Data, info.Stamp())
		return e
	}
	return writeLocalSaveWithRetry(r)
}
func (d *Document) Saved(r SaveRequest) {
	d.wrote(r.Snapshot, r.CRLF)
	d.diskHash = sha256.Sum256(r.Data)
	d.Saving = false
	d.Conflict = false
	d.Missing = false
}

// ObserveDisk never discards dirty buffers. force is used only after explicit reload.
func (d *Document) ObserveDisk(data []byte, readErr error, force bool) error {
	// A hunk mutation can notify the file watcher before its UI completion.
	// Do not mark unseen disk bytes as saved while edits are locked.
	if d.locked() {
		return nil
	}
	if readErr != nil {
		d.Missing = errors.Is(readErr, os.ErrNotExist)
		d.Conflict = true
		return readErr
	}
	hash := sha256.Sum256(data)
	if !force && hash == d.diskHash {
		d.Conflict = false
		d.Missing = false
		return nil
	}
	if !force && (d.Dirty() || d.Saving) {
		d.Conflict = true
		return nil
	}
	if isBinary(data) {
		d.Conflict = true
		return errBinary
	}
	crlf := bytes.Contains(data, []byte("\r\n"))
	text := string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	// External reloads invalidate pending operators and the previous dot change.
	for _, v := range d.views {
		if v.vimEnabled {
			v.vim = vimState{}
		}
	}
	d.hist.group = groupNone
	d.edit(d.sel, textEdit{0, d.buf.Len(), text})
	d.crlf, d.diskCRLF = crlf, crlf
	d.markSaved()
	d.diskHash = hash
	d.Conflict = false
	d.Missing = false
	return nil
}
func isWordRune(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
func (d *Document) Status() string {
	snap := d.buf.Snapshot()
	at := min(d.sel[1], snap.Len())
	line := snap.LineAt(at)
	start, _ := snap.LineRange(line)
	ending := "LF"
	if d.crlf {
		ending = "CRLF"
	}
	return fmt.Sprintf("Ln %d, Col %d  ·  %s  ·  %s", line+1, at-start+1, d.indent.String(), ending)
}
