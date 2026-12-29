package tui

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/virajp/bootstrap/cli/internal/core"
	"github.com/virajp/bootstrap/cli/internal/fail"
	"github.com/virajp/bootstrap/cli/internal/report"
)

// A text of a repository, a values file or a script with a DCS sequence and an
// OSC 8 link, and the same text as the screen shows it.
const (
	rawText  = "\x1bPq\x1b\\\x1b]8;;u\x07"
	safeText = `\x1bPq\x1b\\x1b]8;;u\a`
)

// ownStyle is a color sequence of the TUI.
var ownStyle = regexp.MustCompile("\x1b\\[[0-9;]*m")

// safe fails when the screen shows no <want>, or has a control character that
// is not of a color or a line break of the TUI.
func (s *screen) safe(what, want string) {
	s.t.Helper()
	content := ownStyle.ReplaceAllString(s.m.View().Content, "")
	if !strings.Contains(content, want) {
		s.t.Errorf("%s: the screen does not show %q:\n%q", what, want, content)
	}
	for _, r := range content {
		if r != '\n' && !unicode.IsPrint(r) {
			s.t.Errorf("%s: the screen has the character %q:\n%q", what, r, content)
			return
		}
	}
}

// TestShowText: a text is an escape one time, a normal text stays, and the
// functions that measure a text measure the escapes.
func TestShowText(t *testing.T) {
	for in, want := range map[string]string{
		rawText:              safeText,
		"a\tb":               "a    b",
		`C:\x "é" ▸ …`:       `C:\x "é" ▸ …`,
		"\u009b2J\u202e\x7f": `\u009b2J\u202e\x7f`,
	} {
		got := showText(in)
		if got != want {
			t.Errorf("showText(%q) = %q, want %q", in, got, want)
		}
		if again := text(got).text; again != got {
			t.Errorf("a second time: %q, want %q", again, got)
		}
	}
	if got := fit("\x1b[2J", 5); got != `\x1b…` {
		t.Errorf("fit: %q", got)
	}
	if got := cell("\x1b[2J", 5, holdTicks); got != `x1b[2` {
		t.Errorf("cell: %q", got)
	}
	if got := strings.Join(wrap("a \x1b[2J b", 9), "|"); got != `a \x1b[2J|b` {
		t.Errorf("wrap: %q", got)
	}
}

// TestFieldCaret: the caret of a field is at its place after a character that
// shows as an escape.
func TestFieldCaret(t *testing.T) {
	in := newInput()
	in.SetValue("a\u202eb")
	in.SetCursor(2)
	f := &form{fields: []formField{{in: in}}}
	if got := f.fieldLine(0).plain(); !strings.HasPrefix(got, `a\u202e▏b `) {
		t.Errorf("the field: %q", got)
	}
}

// TestEscapeDetected: a warning, a note, an evidence path and a message of the
// detection show no raw control character.
func TestEscapeDetected(t *testing.T) {
	s := detectedProjects(t, nil, func(d *core.Detection) {
		d.Warnings = []string{"the folder " + rawText + " has no name"}
		d.Found["glim"] = core.Detected{Result: "match", Evidence: []string{rawText}, Message: "found " + rawText}
	})
	s.safe("a warning", "the folder "+safeText+" has no name")
	s.press("right")
	s.safe("an evidence path", "Evidence   "+safeText)
	s.safe("a message", "found "+safeText+". Press space")

	s = openScreen(t, repoSide, nil)
	s.press("tab", "tab", "tab")
	s.send(detectMsg{seq: s.m.detSeq, d: &core.Detection{State: s.m.state, Notes: []string{rawText}}})
	s.safe("a note with no proposal", safeText)
}

// TestEscapeConfig: a value of repo.toml and an edit show no raw control character on
// the tab Config.
func TestEscapeConfig(t *testing.T) {
	const raw, safe = "\x1b[2J", `\u001b[2J`
	s := openConfig(t, map[string]string{repoValues: strings.Replace(configFiles()[repoValues], `"Sample"`, `"a \u001b[2J"`, 1)})
	s.toRow("Repository", "product_name")
	s.safe("a value", safe)
	s.m.list.Config = []core.ConfigEdit{{File: core.RepoValues, Path: []string{"product_name"}, Value: "b " + raw}}
	s.m.refreshAll()
	s.safe("an edit", `"b `+safe)
	s.press("e")
	s.safe("the form", safe)
}

// TestEscapeApplied: a sync outcome, an engine error and the path of a file that
// went back show no raw control character.
func TestEscapeApplied(t *testing.T) {
	s, c := macApply(t)
	c.res = core.ApplyResult{Code: fail.Other, Synced: true, Feature: true, Outcomes: []report.Result{
		{Kind: report.Failed, Path: "~/" + rawText, Text: "bad " + rawText},
	}}
	s.send(appliedMsg{c: c})
	s.safe("a sync outcome", "✗ ~/"+safeText+": bad "+safeText)

	s = reviewAdd(t)
	c = reviewApply(t, s)
	c.res = core.ApplyResult{Code: fail.Other, Err: errors.New("first\n" + rawText)}
	s.send(appliedMsg{c: c})
	s.safe("an error of Apply", "✗ first\n  ✗ "+safeText)

	s = reviewAdd(t)
	c = reviewApply(t, s)
	c.res = core.ApplyResult{Code: fail.Other, Synced: true, PutBack: []string{filepath.Join(s.home, "repo", rawText)}}
	s.send(appliedMsg{c: c})
	s.safe("a file that went back", safeText+" back as it was before Apply")

	s = reviewAdd(t)
	s.m.plan = func(core.Side, core.List, bool) (*core.PlanResult, error) {
		return nil, &core.Problem{Code: fail.Usage, Msg: "cannot read " + rawText}
	}
	s.press("r")
	s.run()
	s.safe("an engine error", "cannot read "+safeText)
}

// TestEscapePick: a wrong pick of the values file shows no raw control character
// in the review, in the form of Apply and in the form of e. A plan warning
// shows none.
func TestEscapePick(t *testing.T) {
	wrong := viewerPick
	wrong.Tool = rawText
	s, _ := reviewPicks(t, wrong)
	s.safe("a wrong pick in the review", "defaults.viewer of kegger is "+safeText)
	s.press("enter")
	s.safe("a wrong pick in the form of Apply", safeText+" is not one of the tools")

	s = editPicks(t, "", core.PickState{Pick: wrong, Set: true})
	s.press("e")
	s.run()
	s.safe("a wrong pick in the form of e", safeText+" is not one of the tools")

	s = reviewAdd(t)
	reviewPlan(s, []string{reviewTools}, nil, "a value "+rawText)
	s.press("r")
	s.run()
	s.safe("a warning of the plan", "a value "+safeText)
}
