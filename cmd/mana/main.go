package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
	"mana/internal/agent"
	"mana/internal/changes"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/theme"
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
)

type sessionView struct {
	standalone                bool
	owner                     *sessionView
	data                      *workspace.Session
	term                      *terminal.Terminal
	terminalHandle            ui.Handle
	running                   bool
	attention                 int
	message, diff             string
	list                      ui.ListState
	lines                     []string
	generation                int
	agentID                   string
	monitor                   *changes.Monitor
	watchGeneration           int
	watchRevision             uint64
	diffError                 string
	updated                   time.Time
	rowKeys                   []string
	hasBackup                 bool
	reviewKey                 string
	reviewInputs              []review.Input
	reviewMode                string
	reviewLayers              map[string][]review.Input
	reviewModel               *review.Model
	reviewList                ui.ListState
	reviewKeys                []string
	reviewInlineKeys          []string
	reviewSplit, reviewFull   bool
	reviewAuto                bool
	reviewRenderedSplit       bool
	reviewLayoutKnown         bool
	reviewOpen                map[string]bool
	reviewLoading             bool
	reviewOnly                bool
	reviewLabel               string
	reviewRevealID            string
	reviewRevealPath          string
	reviewAnchorRow           int
	reviewSelecting           bool
	reviewSelectedKey         string
	reviewSelectedSplit       bool
	reviewSelectedN           int
	reviewNotesBase           *review.Model
	reviewNotesGen            int
	reviewNotesFollowing      bool
	wordCache                 diffWordCache
	reviewBuild, reviewCursor int
}
type application struct {
	scopeClose               *scopeClose
	explicitFolder           bool
	projectNavExpanded       bool
	restoredProjects         map[string]bool
	projectRestorePending    string
	keyTerm                  *sessionView
	terminalLifetimes        map[*terminal.Terminal]string
	settings                 *settings.Settings
	settingsDraft            settings.Prefs
	settingsOpen             bool
	lastDiffLayout           string
	layoutApplied            bool
	stopSettings             func()
	pal                      *theme.Palette
	rain                     rainState
	blurred                  bool
	services                 ui.Services
	commandUsed              []string
	commandMode              bool
	commandCache             []command
	commandShortcutsCache    []commandShortcut
	quickSymbols             symbolState
	recents                  recentPicker
	branches                 *branchPicker
	reviews                  map[string]*reviewState
	reviewRoot               string
	terminalTransfers        []*terminalTransfer
	keys                     *keyboardState
	store                    *workspace.Store
	sourceIndex              *sourcecontrol.Manager
	sourceBusyScope          string
	win                      *mygo.Window
	projects                 []string
	folderSessions           map[string]bool
	sessions                 []*sessionView
	project                  string
	selected                 *sessionView
	name, status             string
	busy, tabTerminal        bool
	failures                 uint64
	frame                    uint64
	frameAt                  time.Time
	preview                  *workspace.Preview
	hunkPreview              *workspace.HunkPreview
	hunkBusyRoot             string
	fileBusyRoot             string
	filePrompt               *filePrompt
	trashFile                func(string) error
	sshHosts                 map[string]*sshView
	sshDialog                bool
	sshURL                   string
	portPrompt               *portPrompt
	sshAliases               []string
	sshCancel                context.CancelFunc
	vimEnabled               bool
	agents                   agent.Config
	editingAgent             bool
	editProfile, editCommand string
	watchContext             context.Context
	stopWatch                context.CancelFunc
	files                    map[string]*fileWorkspace
	showFiles, quickOpen     bool
	scmVisible               bool
	quickQuery               string
	showSearch               bool
	quickSelection           int
	quitPrompt, allowQuit    bool
	dispatch                 func(func())
}

var bg = ui.Hex("#10151d")
var panel = ui.Hex("#171e29")
var ink = ui.Hex("#d9e2ef")
var muted = ui.Hex("#8795aa")
var accent = ui.Hex("#8fdfc4")
var amber = ui.Hex("#f2bd72")

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--demo-agent" {
		if err := demoAgent(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	state := flag.String("state", "", "session storage directory")
	repo := flag.String("repo", "", "open a repository")
	smoke := flag.String("smoke-report", "", "run native terminal and rollback smoke test, then write JSON report")
	flag.Parse()
	if *smoke != "" {
		f, err := os.OpenFile(*smoke+".log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			log.SetOutput(f)
			defer f.Close()
			log.Println("smoke startup")
			defer log.Println("main returned")
		}
	}
	if *state == "" {
		base, e := os.UserConfigDir()
		if e != nil {
			log.Fatal(e)
		}
		*state = filepath.Join(base, "MANA Code", "prototype")
	}
	store, e := workspace.New(*state)
	if e != nil {
		log.Fatal(e)
	}
	profiles, e := agent.Load(store.Root)
	if e != nil {
		log.Fatal(e)
	}
	a := &application{store: store, agents: profiles, name: "New task", status: "Ready · changes stay isolated in session worktrees"}
	prefs, err := loadEditorPreferences(store.Root)
	if err != nil {
		a.reportError("Editor settings: " + err.Error())
	} else {
		a.vimEnabled = prefs.Vim
	}
	for _, s := range store.Sessions {
		a.addSession(s)
	}
	if *repo != "" {
		root, e := workspace.Root(*repo)
		if e != nil {
			log.Fatal(e)
		}
		a.addProject(root)
		a.selected = nil
		a.showFiles = true
		a.explicitFolder = true
	}
	mygo.App.WhenReady(func() {
		log.Println("native application ready")
		a.win = mygo.NewWindow(mygo.WindowOptions{Title: "MANA Code · Prototype 0.42", Width: 1280, Height: 860, Content: ui.View(a.view)})
		a.startSettingsWatch()
		a.startKeybindingsWatch()
		a.applyPreferences()
		a.win.OnFocus(func() { a.blurred = false })
		a.win.OnBlur(func() { a.blurred = true; a.resetKeys(); a.autoSaveAll() })
		a.watchContext, a.stopWatch = context.WithCancel(context.Background())
		for _, s := range a.sessions {
			a.startMonitor(s)
		}
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if a.fileBusyRoot != "" {
				e.PreventDefault()
				a.status = "Wait for the file operation to finish before closing."
				return
			}
			if !a.allowQuit && a.anyDirty() {
				e.PreventDefault()
				a.quitPrompt = true
				return
			}
			for _, f := range a.files {
				a.persistFileLayout(f)
			}
		})
		a.win.OnClosed(func() {
			if a.stopSettings != nil {
				a.stopSettings()
			}
			if a.keys != nil && a.keys.stop != nil {
				a.keys.stop()
			}
			for _, f := range a.files {
				f.close()
			}
			log.Println("native window closed")
			if a.stopWatch != nil {
				a.stopWatch()
			}
			for _, s := range a.sessions {
				a.cancelTerminalTransfers(s)
				if s.term != nil {
					s.term.Close()
				}
			}
			for _, v := range a.sshHosts {
				if v.unsubscribe != nil {
					v.unsubscribe()
				}
			}
			remote.Shutdown()
			mygo.App.Quit()
		})
		if a.selected != nil {
			a.refresh()
		}
		if *smoke != "" {
			a.smoke(*smoke)
		}
	})
	if e = mygo.App.Run(); e != nil {
		log.Fatal(e)
	}
}
func (a *application) post(f func()) {
	if a.dispatch != nil {
		a.dispatch(f)
		return
	}
	if a.win != nil {
		a.win.Update(f)
	} else {
		f()
	}
}
func (a *application) job(label string, work func() (func(), error)) {
	if a.busy {
		return
	}
	a.busy = true
	a.status = label
	go func() {
		done, e := work()
		a.post(func() {
			a.busy = false
			if e != nil {
				a.reportError("Error: " + e.Error())
				return
			}
			if done != nil {
				done()
			}
		})
	}()
}
func (a *application) addProject(root string) {
	delete(a.restoredProjects, root)
	if a.settings != nil {
		a.settings.ClosedProjects = slices.DeleteFunc(a.settings.ClosedProjects, func(p string) bool { return p == root })
		a.openWorkspaceState(root)
	}
	for _, p := range a.projects {
		if p == root {
			a.project = p
			return
		}
	}
	a.projects = append(a.projects, root)
	a.project = root
	if a.settings != nil {
		a.keepProjectOrder()
	}
}
func (a *application) addSession(s *workspace.Session) *sessionView {
	a.addProject(s.Project)
	if len(a.agents.Profiles) == 0 {
		a.agents = agent.Defaults()
	}
	v := &sessionView{data: s, hasBackup: s.Backup != "", agentID: a.agents.For(s.ID, s.Project).ID, diff: "Loading session changes…", message: "Stopped"}
	if a.settings != nil {
		setReviewLayout(v, a.settings.DiffLayout)
	}
	v.list.Key = func(row int) any {
		if row >= 0 && row < len(v.rowKeys) {
			return v.rowKeys[row]
		}
		return row
	}
	a.sessions = append(a.sessions, v)
	a.selected = v
	a.keepActiveProject()
	if a.watchContext != nil {
		a.startMonitor(v)
	}
	return v
}
func (a *application) selectSession(s *sessionView) {
	a.addProject(s.data.Project)
	a.openWorkspaceState(s.data.Dir)
	a.scmVisible = false
	a.hunkPreview = nil
	a.selected = s
	a.project = s.data.Project
	a.preview = nil
	a.keepActiveProject()
	a.refresh()
}
func (a *application) alert(s *sessionView, message string) {
	if !s.standalone && a.workspaceClosed(s.data.Project, s.data.Dir) {
		return
	}
	s.attention++
	s.message = message
	if s.standalone && s.owner != nil {
		s.owner.message = message
	}
}
func (a *application) nextAttention() {
	var shell *sessionView
	a.eachTerminal(func(s *sessionView) {
		if shell == nil && s.standalone && s.attention > 0 {
			shell = s
		}
	})
	if shell != nil {
		a.project = shell.data.Project
		a.selected = shell.owner
		a.scmVisible = false
		a.showFiles = true
		a.terminalToPanel(a.files[shell.data.Dir], shell)
		shell.attention = 0
		a.keepActiveProject()
		return
	}
	start := -1
	for i, s := range a.sessions {
		if s == a.selected {
			start = i
			break
		}
	}
	for n := 1; n <= len(a.sessions); n++ {
		v := a.sessions[(start+n)%len(a.sessions)]
		if v.attention > 0 {
			a.selectSession(v)
			return
		}
	}
	a.status = "No sessions need attention."
}
func (a *application) openProject() {
	a.job("Choose a folder…", func() (func(), error) {
		paths, e := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.win, Title: "Open folder", Directory: true})
		if e != nil || len(paths) == 0 {
			return func() { a.status = "Ready" }, e
		}
		root, sessions, e := resolveFolder(paths[0])
		return func() { a.activateFolder(root, sessions) }, e
	})
}
func (a *application) create() {
	root, name := a.project, strings.TrimSpace(a.name)
	if root == "" || name == "" {
		return
	}
	if !a.sessionFolderAvailable() {
		a.status = "Isolated sessions need a Git repository with an initial commit."
		return
	}
	a.job("Creating isolated worktree…", func() (func(), error) {
		s, e := a.store.Create(root, name)
		return func() {
			a.addSession(s)
			a.status = "Session created from HEAD. Source dirty files remain in the source worktree."
			a.refresh()
		}, e
	})
}
func (a *application) launch(s *sessionView, command []string) {
	a.ensureSettings()
	prefs := a.settings.Prefs
	prefs.FontFeatures = append([]string(nil), prefs.FontFeatures...)
	if a.busy || s == nil || s.running {
		return
	}
	a.cancelTerminalTransfers(s)
	s.running = true
	s.generation++
	gen := s.generation
	if s.term != nil {
		s.term.Close()
		s.term = nil
	}
	s.message = "Running"
	a.preview = nil
	a.job("Starting Ghostty terminal…", func() (func(), error) {
		dir := s.data.Dir
		if remote.Is(dir) {
			dir = ""
		}
		copyOnSelect := terminal.CopyOnSelectNone
		if prefs.TerminalCopyOnSelect {
			copyOnSelect = terminal.CopyOnSelectClipboard
		}
		opts := terminal.Options{Dir: dir, Command: command, Scrollback: 2 << 20,
			Font: terminalFont(prefs), Theme: theme.For(prefs.Theme, false).Terminal(), DarkTheme: theme.For(prefs.Theme, true).Terminal(), CopyOnSelect: copyOnSelect,
			OnKey: func(mods ui.Modifiers, key ui.Key) bool {
				return a.terminalKey(s, gen, mods, key)
			},
			OpenLink: func(link string) bool {
				return a.remoteTerminalLink(s.data.Dir, link)
			},
			OnBell: func() {
				a.post(func() {
					if s.generation == gen {
						a.alert(s, "Bell · needs attention")
					}
				})
			},
			OnNotify: func(title, body string) {
				a.post(func() {
					if s.generation == gen {
						a.alert(s, strings.TrimSpace(title+" "+body))
					}
				})
			},
			OnExit: func(code int) {
				a.post(func() {
					if s.generation != gen {
						return
					}
					s.running = false
					a.cancelTerminalTransfers(s)
					a.alert(s, fmt.Sprintf("Process exited (%d)", code))
					if a.selected == s {
						a.refresh()
					}
				})
			},
		}
		a.configureTerminalClipboard(&opts, s, gen)
		term, e := terminal.New(opts)
		if e != nil {
			return func() {
				s.running = false
				s.message = "Start failed"
				a.reportError("Terminal error: " + e.Error())
				if !s.standalone {
					a.refreshSession(s)
				}
			}, nil
		}
		return func() {
			if s.generation != gen || !a.knownTerminal(s) {
				a.trackTerminal(s.data.Dir, term)
				term.Close()
				return
			}
			s.term = term
			a.trackTerminal(s.data.Dir, term)
			a.applyPreferences()
			a.status = "Terminal started · " + s.data.Name
			if !s.standalone {
				a.refreshSession(s)
			}
		}, nil
	})
}
func shell(command string) []string {
	if runtime.GOOS == "windows" {
		if command != "" {
			return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-Command", command}
		}
		return []string{"powershell.exe", "-NoLogo", "-NoProfile"}
	}
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	if command != "" {
		return []string{sh, "-lc", command}
	}
	return []string{sh, "-l"}
}
func (a *application) prepare(undo bool) {
	a.scmVisible = false
	s := a.selected
	if s == nil || a.runningTerminalIn(s.data.Dir) {
		return
	}
	if a.dirtyRoot(s.data.Dir) {
		a.status = "Save or discard this worktree's editor buffers before rollback."
		return
	}
	a.job("Checking rollback scope…", func() (func(), error) {
		p, e := a.store.Preview(s.data, undo)
		return func() {
			if a.selected != s {
				return
			}
			a.preview = &p
			a.status = fmt.Sprintf("Preview: %d files. Session must have no external writers.", p.Files)
		}, e
	})
}
func (a *application) apply() {
	s, p := a.selected, a.preview
	if s == nil || p == nil || a.runningTerminalIn(s.data.Dir) {
		return
	}
	if a.dirtyRoot(s.data.Dir) {
		a.status = "Save or discard this worktree's editor buffers before rollback."
		return
	}
	a.preview = nil
	a.job("Saving recovery checkpoint and applying…", func() (func(), error) {
		e := a.store.Apply(s.data, *p)
		return func() { s.hasBackup = true; a.status = "Checkpoint saved. Operation complete."; a.refreshSession(s) }, e
	})
}
func (a *application) demo() {
	a.job("Preparing two isolated demo sessions…", func() (func(), error) {
		root := filepath.Join(a.store.Root, "demo", workspace.ID())
		if e := os.MkdirAll(root, 0755); e != nil {
			return nil, e
		}
		for _, args := range [][]string{{"init"}, {"config", "user.name", "MANA Demo"}, {"config", "user.email", "demo@mana.local"}} {
			if _, e := workspace.Git(root, args...); e != nil {
				return nil, e
			}
		}
		if e := os.WriteFile(filepath.Join(root, "hello.go"), []byte("package demo\n\nfunc Greeting() string {\n\treturn \"Hello\"\n}\n"), 0644); e != nil {
			return nil, e
		}
		if e := os.WriteFile(filepath.Join(root, "README.md"), []byte("# MANA demo\n\nOpen Markdown preview and try Vim mode.\n\n- [x] Isolated sessions\n- [ ] Review agent changes\n"), 0644); e != nil {
			return nil, e
		}
		if _, e := workspace.Git(root, "add", "."); e != nil {
			return nil, e
		}
		if _, e := workspace.Git(root, "commit", "-m", "Demo baseline"); e != nil {
			return nil, e
		}
		// A dirty source file demonstrates that session rollback never touches source edits.
		if e := os.WriteFile(filepath.Join(root, "my-notes.txt"), []byte("Keep my original work.\n"), 0644); e != nil {
			return nil, e
		}
		one, e := a.store.Create(root, "Agent A · greeting")
		if e != nil {
			return nil, e
		}
		two, e := a.store.Create(root, "Agent B · alternative")
		if e != nil {
			return nil, e
		}
		return func() {
			x := a.addSession(one)
			a.addSession(two)
			a.selected = x
			a.status = "Demo ready. Run each demo agent, then review and roll back one session."
		}, nil
	})
}
func demoAgent(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("demo agent expects worktree and variant")
	}
	dir, variant := args[0], args[1]
	current, e := os.Getwd()
	if e != nil {
		return e
	}
	if filepath.Clean(current) != filepath.Clean(dir) {
		return fmt.Errorf("demo agent started in wrong directory")
	}
	// Only operate on MANA's generated demo repository.
	if !strings.Contains(filepath.ToSlash(dir), "/worktrees/") {
		return fmt.Errorf("demo requires a managed worktree")
	}
	b, e := workspace.Git(dir, "log", "-1", "--format=%s")
	if e != nil || strings.TrimSpace(string(b)) != "Demo baseline" {
		return fmt.Errorf("not a demo repository")
	}
	if variant == "notify-only" {
		time.Sleep(2 * time.Second)
		fmt.Print("\a\x1b]9;MANA background project needs review\a")
		time.Sleep(3 * time.Second)
		return nil
	}
	fmt.Println("MANA demo agent", variant, "is working in", dir)
	time.Sleep(2 * time.Second)
	text := "package demo\n\nfunc Greeting() string {\n\treturn \"Hello from agent " + variant + "\"\n}\n"
	if e = os.WriteFile(filepath.Join(dir, "hello.go"), []byte(text), 0644); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "agent-"+variant+".txt"), []byte("A new file owned by this demo session.\n"), 0644); e != nil {
		return e
	}
	fmt.Print("\a\x1b]9;Demo agent " + variant + " needs review\a")
	fmt.Println("\nDone. Review this session's changes in MANA.")
	time.Sleep(3 * time.Second)
	return nil
}
func (a *application) view(c *ui.Context) {
	if now := c.Now(); a.frameAt != now {
		a.frameAt = now
		a.frame++
	}
	a.services = c.Services()
	a.applyPalette(c)
	a.pruneTerminals()
	a.closeScopeTick()
	if a.projectRestorePending != "" && a.project == "" && !a.busy {
		root := a.projectRestorePending
		a.projectRestorePending = ""
		a.showProject(root)
	}
	a.ensureKeys().focus = placeNone
	a.autoSaveTick()
	a.pumpCommandMacro(c)
	frame := ui.Column(c).Fill().Background(bg).TextColor(ink).FontSize(13)
	a.commandShortcuts(c, frame)
	if a.defaultOverlay(frame, "go.quickOpen", ui.Cmd, ui.KeyP) || a.defaultOverlay(frame, "go.quickOpen", ui.Ctrl, ui.KeyP) {
		a.openQuick()
	}
	if !a.defaultKeyDisabled("edit.findInFiles", ui.Cmd|ui.Shift, ui.KeyF) && frame.OverlayShortcut(ui.Cmd|ui.Shift, ui.KeyF) {
		a.openSearch()
	}
	if a.defaultOverlay(frame, "go.commands", ui.Cmd|ui.Shift, ui.KeyP) || a.defaultOverlay(frame, "go.commands", ui.Ctrl|ui.Shift, ui.KeyP) {
		a.openCommands()
	}
	if !a.defaultKeyDisabled("file.settings", ui.Cmd, ui.KeyComma) && frame.OverlayShortcut(ui.Cmd, ui.KeyComma) {
		a.openSettings()
	}
	frame.Children(func() {
		ui.Row(c).Wrap().MinHeight(66).Padding(18, 22).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "MANA").FontSize(24).Bold().TextColor(accent)
			ui.Text(c, "CODE  /  SESSION WORKSPACE").SingleLine().FontSize(11).TextColor(muted).Grow(1).MinWidth(0)
			ui.Button(c, "Quick open").OnClick(a.openQuick)
			ui.Button(c, "Source files").Disabled(a.project == "").OnClick(func() {
				a.selected = nil
				a.preview = nil
				a.showFiles = true
				a.scmVisible = false
				a.openWorkspaceState(a.project)
				a.keepActiveProject()
			})
			ui.Button(c, "Next attention").OnClick(a.nextAttention)
			ui.Button(c, "Open folder").Disabled(a.busy).OnClick(a.openProject)
			ui.Button(c, "Recent").Disabled(a.busy).OnClick(a.openRecentPicker)
			ui.Button(c, "Remote SSH").Disabled(a.busy).OnClick(a.openSSH)
			ui.Button(c, "Settings").OnClick(a.openSettings)
		})
		if a.quitPrompt {
			ui.Row(c).Padding(12).Gap(12).Background(panel).Children(func() {
				ui.Text(c, "Unsaved files: save them before quitting, or explicitly discard.").Grow(1).TextColor(amber)
				ui.Button(c, "Cancel close").OnClick(func() { a.cancelCommandMacro(); a.quitPrompt = false })
				ui.Button(c, "Discard and quit").Disabled(a.anySaving()).OnClick(func() { a.allowQuit = true; a.win.Close() })
			})
		}
		a.closeScopeView(c)
		a.searchReplacePromptView(c, a.fileSpace())
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c)
			ui.Column(c).Grow(1).MinWidth(0).Padding(18).Gap(12).Children(func() {
				if a.settingsOpen {
					a.settingsView(c)
					return
				}
				if a.keys.open {
					a.keybindingsView(c)
					return
				}
				a.sshDialogView(c)
				a.sshStatus(c)
				if a.scmVisible && a.project != "" {
					a.scmView(c)
					return
				}
				s := a.selected
				if s == nil {
					if a.project != "" {
						if !a.tabTerminal {
							a.fileView(c)
						}
						if f := a.fileSpace(); f != nil && len(f.terminals) > 0 {
							a.terminalPanelView(c, nil)
						}
						return
					}
					welcome := ui.Column(c).Fill().Center().Gap(16)
					if a.settings.Theme == "matrix" {
						welcome.Draw(func(pt *ui.Painter, r ui.Rect) {
							a.drawRain(pt, r, a.blurred || a.settings.ReduceMotion || c.Preferences().ReduceMotion)
						})
					}
					welcome.Children(func() {
						ui.Text(c, "Your attention, in the right place.").FontSize(29).Bold()
						ui.Text(c, "Open a folder or create the two-agent demo.").TextColor(muted)
						ui.Text(c, "Isolated changes · real Ghostty terminals · reversible checkpoints").TextColor(accent)
						ui.PrimaryButton(c, "Create demo").Disabled(a.busy || a.store == nil).OnClick(a.demo)
					})
					return
				}
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Gap(5).Children(func() { ui.Text(c, s.data.Name).FontSize(23).Bold(); ui.Text(c, s.message).TextColor(muted) })
					if count := a.sessionAttention(s); count > 0 {
						ui.Button(c, fmt.Sprintf("Mark handled (%d)", count)).TextColor(amber).OnClick(func() { a.clearSessionAttention(s); s.message = "Handled" })
					}
					ui.Button(c, "Refresh diff").Disabled(a.busy).OnClick(a.refresh)
				})
				ui.Text(c, s.data.Dir).FontSize(11).TextColor(muted).SingleLine()
				if s.diffError != "" {
					ui.Text(c, "Auto refresh: "+s.diffError).TextColor(amber).FontSize(11).SingleLine()
				}
				ui.Row(c).Gap(8).Children(func() {
					ui.Button(c, "Changes").OnClick(func() { a.showFiles = false })
					ui.Button(c, "Files").OnClick(func() { a.showFiles = true; a.showSearch = false; a.tabTerminal = false })
					ui.Button(c, "Search").OnClick(a.openSearch)
					ui.Button(c, "Preview group revert").Disabled(a.busy || a.runningTerminalIn(s.data.Dir)).OnClick(func() { a.prepare(false) })
					ui.Button(c, "Undo last operation").Disabled(a.busy || a.runningTerminalIn(s.data.Dir) || !s.hasBackup).OnClick(func() { a.prepare(true) })
					ui.Text(c, "Exit the terminal before rollback.").TextColor(muted).FontSize(11)
				})
				if a.preview != nil {
					p := a.preview
					ui.Row(c).Background(a.pal.Modified.Alpha(0.14)).Padding(12).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Text(c, fmt.Sprintf("%d files · recovery checkpoint will be saved", p.Files)).Grow(1).TextColor(amber)
						ui.Button(c, "Cancel").OnClick(func() { a.cancelCommandMacro(); a.preview = nil })
						ui.Button(c, "Confirm · no external writers").Disabled(a.busy || a.runningTerminalIn(s.data.Dir)).OnClick(a.apply)
					})
				}
				if !a.tabTerminal {
					if a.showFiles {
						a.fileView(c)
					} else {
						a.diffView(c, s)
					}
				}
				a.terminalPanelView(c, s)
			})
		})
		ui.Row(c).Height(34).Padding(8, 18).Background(panel).Children(func() {
			a.commandMacroView(c)
			if len(a.keys.chord) > 0 {
				ui.Text(c, "Waiting for next shortcut key…").FontSize(11).TextColor(accent)
			}
			a.terminalTransferView(c)
			ui.Text(c, a.status).FontSize(11).SingleLine().Grow(1).MinWidth(0)
			ui.Text(c, "PROTOTYPE 0.42  ·  "+strings.ToUpper(runtime.GOOS)).FontSize(10).TextColor(muted)
		})
	})
	a.quickView(c)
	a.filePromptView(c)
	a.editorStagePreviewView(c)
	a.portPromptView(c)
	a.recentPickerView(c)
	a.branchPickerView(c)
	a.reviewCommentsView(c)
	a.windowKeys(c)
}
func (a *application) sidebar(c *ui.Context) {
	if a.settings.ProjectTabs && a.project != "" && !a.projectNavExpanded {
		a.projectRail(c)
		return
	}
	ui.Column(c).Width(290).Background(panel).Padding(16).Gap(12).Children(func() {
		if a.settings.ProjectTabs && a.project != "" {
			ui.Button(c, "Collapse project navigation").OnClick(func() { a.projectNavExpanded = false })
		}
		ui.Text(c, "PROJECTS").FontSize(10).Bold().TextColor(muted)
		for _, p := range a.projects {
			count := 0
			a.eachTerminal(func(s *sessionView) {
				if s.data.Project == p {
					count += s.attention
				}
			})
			label := filepath.Base(p)
			if count > 0 {
				label = fmt.Sprintf("● %s  (%d)", label, count)
			}
			b := ui.Button(c.Key("project:"+p), label).WidthPercent(100)
			if count > 0 {
				b.TextColor(amber)
			}
			b.OnClick(func() { a.showProject(p) })
		}
		ui.Text(c, "SESSIONS").FontSize(10).Bold().TextColor(muted)
		ui.Scroll(c).Grow(1).MinHeight(60).Children(func() {
			ui.Column(c).Gap(9).Children(func() {
				for _, s := range a.sessions {
					if s.data.Project != a.project {
						continue
					}
					label := s.data.Name
					if count := a.sessionAttention(s); count > 0 {
						label = fmt.Sprintf("● %s (%d)", label, count)
					}
					card := ui.Column(c.Key(s.data.ID)).Padding(11).Gap(6).Radius(8).Background(bg)
					if s == a.selected {
						card.Border(1, accent)
					}
					card.Children(func() {
						b := ui.Button(c, label).WidthPercent(100)
						if a.sessionAttention(s) > 0 {
							b.TextColor(amber)
						}
						b.OnClick(func() { a.selectSession(s) })
						state := "Stopped"
						if s.running {
							state = "Running"
						}
						ui.Text(c, state+" · isolated worktree").FontSize(10).TextColor(muted)
					})
				}
			})
		})
		a.textInput(c, &a.name).Placeholder("Task name")
		ui.PrimaryButton(c, "New isolated session").Disabled(a.busy || !a.sessionFolderAvailable()).OnClick(a.create)
		if a.project != "" && !a.sessionFolderAvailable() {
			ui.Text(c, "Files and search are available.\nIsolated sessions need a Git repository with an initial commit.").FontSize(11).TextColor(muted)
		} else {
			ui.Text(c, "Each session starts from HEAD.\nSource changes stay untouched.").FontSize(11).TextColor(muted)
		}
	})
}
func (a *application) diffView(c *ui.Context, s *sessionView) {
	ui.Column(c.Key(s.data.ID + "-diff")).Grow(1).MinHeight(90).Background(a.pal.Editor).Radius(8).Padding(8).Children(func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Button(c, "Unified diff").OnClick(func() { setReviewLayout(s, "inline") })
			ui.Button(c, "Side by side").OnClick(func() { setReviewLayout(s, "split") })
			ui.Button(c, "Auto diff layout").OnClick(func() { setReviewLayout(s, "") })
			ui.Button(c, "Review comments").OnClick(a.openReviewComments)
			for _, mode := range []string{workspace.SessionView, workspace.UnstagedView, workspace.StagedView} {
				ui.Button(c, mode+" changes").Disabled(a.busy).OnClick(func() { a.setReviewMode(s, mode) })
			}
			if s.reviewMode == workspace.UnstagedView || s.reviewMode == workspace.StagedView {
				action := "Stage"
				if s.reviewMode == workspace.StagedView {
					action = "Unstage"
				}
				ui.Button(c, action+" all").Disabled(!a.hunkAllowed(s) || len(s.reviewInputs) == 0).OnClick(func() {
					a.startHunk(s, workspace.HunkRequest{SessionID: s.data.ID, View: s.reviewMode, Action: action, Whole: true})
				})
			}
			if s.usesReviewModel() {
				ui.Checkbox(c, &s.reviewFull, "Show all lines").OnClick(func() { a.buildReview(s) })
			}
		})
		ui.Row(c).Padding(6).Children(func() {
			label, comparison := "SESSION CHANGES", "  ·  compared with session start"
			if s.reviewMode == workspace.UnstagedView {
				label = "UNSTAGED CHANGES"
				comparison = "  ·  index → working tree"
			}
			if s.reviewMode == workspace.StagedView {
				label = "STAGED CHANGES"
				comparison = "  ·  HEAD → index"
			}
			ui.Text(c, label).FontSize(10).Bold().TextColor(muted)
			ui.Text(c, comparison).FontSize(10).TextColor(muted)
			label = "  ·  manual"
			if s.monitor != nil {
				label = "  ·  LIVE"
			}
			if !s.updated.IsZero() {
				label += " · " + s.updated.Format("15:04:05")
			}
			ui.Text(c, label).FontSize(10).TextColor(accent)
		})
		if a.hunkPreview != nil && a.hunkPreview.Request.SessionID == s.data.ID {
			unit := "hunk"
			if a.hunkPreview.Request.Whole {
				unit = "file"
			}
			ui.Row(c).Gap(8).Children(func() {
				ui.Text(c, "Revert selected "+unit+": "+a.hunkPreview.Request.Path).Grow(1)
				ui.Button(c, "Confirm "+unit+" revert").Disabled(a.busy || a.runningTerminalIn(s.data.Dir)).OnClick(func() { a.applyHunk(s, *a.hunkPreview) })
				ui.Button(c, "Cancel "+unit+" revert").OnClick(func() { a.cancelCommandMacro(); a.hunkPreview = nil })
			})
		}
		if s.usesReviewModel() {
			a.splitDiffView(c, s)
			return
		}
		if len(s.lines) == 0 {
			s.lines = strings.Split(s.diff, "\n")
			s.rowKeys = diffKeys(s.lines)
		}
		ui.List(c, &s.list, len(s.lines), func(i int) {
			line := s.lines[i]
			color := ink
			background := ui.Transparent
			if strings.HasPrefix(line, "+") {
				color = accent
				background = a.pal.Added.Alpha(0.14)
			} else if strings.HasPrefix(line, "-") {
				color = a.pal.Removed
				background = a.pal.Removed.Alpha(0.14)
			} else if strings.HasPrefix(line, "@@") {
				color = a.pal.Changed
			}
			ui.Row(c).MinHeight(20).Background(background).Padding(1, 8).Children(func() {
				ui.Text(c, fmt.Sprintf("%4d", i+1)).Font("monospace").FontSize(11).TextColor(muted).Width(45)
				ui.Text(c, line).Font("monospace").FontSize(12).TextColor(color).SingleLine()
			})
		}).Grow(1)
	})
}
