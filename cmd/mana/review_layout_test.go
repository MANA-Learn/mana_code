package main

import (
	"image/png"
	"os"
	"testing"
)

func TestReviewAutomaticLayoutResizeFontAndExplicitChoice(t *testing.T) {
	t.Setenv("MANA_SCM_COMMIT_NARROW", "1")
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	if e := tt.Click("Changes: code.txt"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	tt.Frame()
	tt.Frame()
	s := scmDisplayed(a, f).review
	if !s.reviewAuto || s.reviewRenderedSplit {
		t.Fatal("narrow window did not choose inline")
	}
	for _, text := range []string{"index", "disk"} {
		r, ok := tt.Find(text)
		if !ok || r.X >= 960 || r.Y >= 800 {
			t.Fatalf("%q is outside narrow review viewport: %+v, %v", text, r, ok)
		}
	}
	old, ok := tt.Find("disk")
	if !ok {
		t.Fatal("new side missing")
	}
	p := a.settings.Prefs
	p.FontSize = 17
	p.LineHeight = 2
	p.FontWeight = 500
	a.settings.SetPrefs(p)
	a.applyPreferences()
	tt.Frame()
	tt.Frame()
	larger, ok := tt.Find("disk")
	if !ok || larger.H <= old.H {
		t.Fatal("diff did not follow selected font/line height", old, larger)
	}
	if out := os.Getenv("MANA_REVIEW_LAYOUT_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
	tt.SetSize(2400, 1000)
	tt.Frame()
	tt.Frame()
	if !s.reviewRenderedSplit {
		t.Fatal("wide viewport did not choose split")
	}
	p.FontSize = 28
	a.settings.SetPrefs(p)
	a.applyPreferences()
	tt.Frame()
	tt.Frame()
	if s.reviewRenderedSplit {
		t.Fatal("automatic layout did not account for larger font")
	}
	if e := tt.Click("SCM side by side"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if s.reviewAuto || !s.reviewRenderedSplit {
		t.Fatal("explicit split choice ignored")
	}
	p.FontWeight = 600
	a.settings.SetPrefs(p)
	a.applyPreferences()
	tt.Frame()
	if s.reviewAuto || !s.reviewRenderedSplit {
		t.Fatal("font preference reset an explicit layout choice")
	}
	if e := tt.Click("SCM inline diff"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if s.reviewAuto || s.reviewRenderedSplit {
		t.Fatal("explicit inline choice ignored")
	}
	if e := tt.Click("SCM auto layout"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if !s.reviewAuto || s.reviewRenderedSplit {
		t.Fatal("automatic layout was not restored")
	}
}
