// Package changes refreshes session diffs from filesystem events, without idle Git polling.
package changes

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/review"
	"mana/internal/workspace"
)

const Debounce = 180 * time.Millisecond
const MaxDelay = 900 * time.Millisecond

type Result struct {
	Diff     string
	Err      error
	Revision uint64
	Review   []review.Input
	Layers   map[string][]review.Input
	Key      string
}
type Monitor struct {
	request chan struct{}
	cancel  context.CancelFunc
	done    chan struct{}
	once    sync.Once
}

func Start(parent context.Context, dir string, read func() (string, error), publish func(Result)) (*Monitor, error) {
	return StartDetailed(parent, dir, func() Result { d, e := read(); return Result{Diff: d, Err: e} }, publish)
}
func StartDetailed(parent context.Context, dir string, read func() Result, publish func(Result)) (*Monitor, error) {
	if remote.Is(dir) {
		ctx, cancel := context.WithCancel(parent)
		m := &Monitor{make(chan struct{}, 1), cancel, make(chan struct{}), sync.Once{}}
		go func() {
			defer close(m.done)
			timer := time.NewTimer(0)
			defer timer.Stop()
			var last, key, errtext string
			var revision uint64
			for {
				select {
				case <-ctx.Done():
					return
				case <-m.request:
				case <-timer.C:
				}
				result := read()
				msg := ""
				if result.Err != nil {
					msg = result.Err.Error()
				}
				if ctx.Err() != nil {
					return
				}
				if revision == 0 || last != result.Diff || key != result.Key || errtext != msg {
					revision++
					result.Revision = revision
					publish(result)
					last, key, errtext = result.Diff, result.Key, msg
				}
				timer.Reset(3 * time.Second)
			}
		}()
		return m, nil
	}
	w, e := fsnotify.NewWatcher()
	if e != nil {
		return nil, e
	}
	ctx, cancel := context.WithCancel(parent)
	m := &Monitor{make(chan struct{}, 1), cancel, make(chan struct{}), sync.Once{}}
	go m.run(ctx, w, dir, read, publish)
	return m, nil
}
func (m *Monitor) Request() {
	select {
	case m.request <- struct{}{}:
	default:
	}
}
func (m *Monitor) Close()                { m.once.Do(m.cancel) }
func (m *Monitor) Done() <-chan struct{} { return m.done }

func (m *Monitor) run(ctx context.Context, w *fsnotify.Watcher, dir string, read func() Result, publish func(Result)) {
	defer close(m.done)
	defer w.Close()
	watches := map[string]bool{}
	gitdir := ""
	var previous, previousError string
	var previousKey string
	var last Result
	first := true
	var revision uint64
	// The first event is a full read. Subsequent work is driven only by real changes.
	timer := time.NewTimer(0)
	defer timer.Stop()
	pending := true
	burst := time.Now()
	topologyDirty := true
	schedule := func() {
		now := time.Now()
		if !pending {
			pending = true
			burst = now
		}
		due := now.Add(Debounce)
		if max := burst.Add(MaxDelay); due.After(max) {
			due = max
		}
		timer.Reset(time.Until(due))
	}
	emit := func(result Result) {
		d, e := result.Diff, result.Err
		if ctx.Err() != nil {
			return
		}
		msg := ""
		if e != nil {
			msg = e.Error()
		}
		if !first && d == previous && msg == previousError && result.Key == previousKey {
			return
		}
		first = false
		previous, previousError = d, msg
		previousKey = result.Key
		last = result
		revision++
		result.Revision = revision
		publish(result)
	}
	emitError := func(e error) { r := last; r.Diff = previous; r.Err = e; emit(r) }
	for {
		select {
		case <-ctx.Done():
			return
		case <-m.request:
			topologyDirty = true
			schedule()
		case event, ok := <-w.Events:
			if !ok {
				return
			}
			if relevant(dir, gitdir, event) {
				if event.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) != 0 {
					topologyDirty = true
				}
				if watches[event.Name] && event.Op&(fsnotify.Remove|fsnotify.Rename) != 0 {
					delete(watches, event.Name)
				}
				schedule()
			}
		case e, ok := <-w.Errors:
			if !ok {
				return
			}
			emitError(fmt.Errorf("file watcher: %w", e))
			topologyDirty = true
			schedule()
		case <-timer.C:
			pending = false
			if ctx.Err() != nil {
				return
			}
			if topologyDirty {
				dirs, gd, e := watchDirs(dir)
				if e != nil {
					emitError(e)
					continue
				}
				gitdir = gd
				for path := range dirs {
					if !watches[path] {
						if e = w.Add(path); e != nil {
							if errors.Is(e, os.ErrNotExist) {
								e = nil
								continue
							}
							break
						}
						watches[path] = true
					}
				}
				if e != nil {
					emitError(fmt.Errorf("watch directories: %w", e))
					continue
				}
				for path := range watches {
					if !dirs[path] {
						_ = w.Remove(path)
						delete(watches, path)
					}
				}
				topologyDirty = false
			}
			emit(read())
		}
	}
}

func relevant(dir, gitdir string, e fsnotify.Event) bool {
	if e.Op&fsnotify.Chmod != 0 && e.Op&^fsnotify.Chmod == 0 {
		return false
	}
	if gitdir != "" && filepath.Dir(e.Name) == gitdir {
		base := filepath.Base(e.Name)
		return base == "HEAD" || base == "index" || base == "packed-refs"
	}
	rel, err := filepath.Rel(dir, e.Name)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func watchDirs(dir string) (map[string]bool, string, error) {
	dirs := map[string]bool{dir: true}
	b, e := workspace.Git(dir, "rev-parse", "--absolute-git-dir")
	if e != nil {
		return nil, "", e
	}
	gd := filepath.Clean(strings.TrimSpace(string(b)))
	dirs[gd] = true
	// Watch only directories containing tracked or visible untracked files.
	// Git excludes node_modules and other ignored output without hard-coded names.
	b, e = workspace.Git(dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if e != nil {
		return nil, gd, e
	}
	for _, name := range strings.Split(string(b), "\x00") {
		if name == "" {
			continue
		}
		rel := filepath.FromSlash(name)
		if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		for path := filepath.Dir(filepath.Join(dir, rel)); path != dir; path = filepath.Dir(path) {
			dirs[path] = true
		}
	}
	// Empty directories also need a watch: their first file can arrive much later.
	// Prune ignored directory roots before walking, so dependency trees stay cheap.
	b, e = workspace.Git(dir, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	if e != nil {
		return nil, gd, e
	}
	ignored := map[string]bool{}
	for _, name := range strings.Split(string(b), "\x00") {
		if strings.HasSuffix(name, "/") {
			ignored[filepath.Clean(filepath.Join(dir, filepath.FromSlash(name)))] = true
		}
	}
	e = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if d.Name() == ".git" || ignored[path] {
			return filepath.SkipDir
		}
		dirs[path] = true
		return nil
	})
	if e != nil {
		return nil, gd, e
	}
	return dirs, gd, nil
}
