package tui

import "testing"

func TestFit(t *testing.T) {
	for _, c := range []struct {
		in   string
		w    int
		want string
	}{
		{"abc", 5, "abc  "},
		{"abcde", 5, "abcde"},
		{"abcdef", 5, "abcd…"},
		{"éééééé", 3, "éé…"},
		{"abc", 0, ""},
	} {
		if got := fit(c.in, c.w); got != c.want {
			t.Errorf("fit(%q, %d) = %q, want %q", c.in, c.w, got, c.want)
		}
	}
}

func TestCell(t *testing.T) {
	long := "abcdefgh"
	// A row without the cursor, a short text and the hold: the cut text.
	for _, tick := range []int{-1, 0, holdTicks - 1} {
		if got := cell(long, 5, tick); got != "abcd…" {
			t.Errorf("cell at tick %d = %q", tick, got)
		}
	}
	if got := cell("abc", 5, 30); got != "abc  " {
		t.Errorf("a short text scrolls: %q", got)
	}
	// After the hold, the text moves one character for each tick, and comes
	// back after its end and the gap.
	if got := cell(long, 5, holdTicks); got != "bcdef" {
		t.Errorf("first step = %q", got)
	}
	if got := cell(long, 5, holdTicks+len(long)); got != "  abc" {
		t.Errorf("gap = %q", got)
	}
	period := holdTicks + len(long) + loopGap
	if got := cell(long, 5, period); got != "abcd…" {
		t.Errorf("a new hold = %q", got)
	}
}

func TestPaneMove(t *testing.T) {
	p := pane{height: paneH}
	for range 20 {
		p.rows = append(p.rows, nil)
	}
	p.move(15)
	if p.cursor != 15 || p.top != 15-paneH+1 {
		t.Errorf("cursor %d top %d", p.cursor, p.top)
	}
	p.move(-100)
	if p.cursor != 0 || p.top != 0 {
		t.Errorf("cursor %d top %d", p.cursor, p.top)
	}
	p.move(100)
	if p.cursor != 19 {
		t.Errorf("cursor %d", p.cursor)
	}
}

func TestWrap(t *testing.T) {
	got := wrap("one two three  four", 9)
	want := []string{"one two", "three", "four"}
	if len(got) != len(want) {
		t.Fatalf("wrap = %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("wrap = %q, want %q", got, want)
		}
	}
	if got := wrap("", 5); len(got) != 0 {
		t.Errorf("wrap of nothing = %q", got)
	}
}

func TestAndList(t *testing.T) {
	for _, c := range []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{"a"}, "a"},
		{[]string{"a", "b"}, "a and b"},
		{[]string{"a", "b", "c"}, "a, b and c"},
	} {
		if got := andList(c.in); got != c.want {
			t.Errorf("andList(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLayoutFor(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want layout
	}{
		{100, 25, layout{w: 100, h: 25, left: 30, right: 69, paneH: 11, bottom: 7}},
		{80, 20, layout{w: 100, h: 25, left: 30, right: 69, paneH: 11, bottom: 7}},
		{200, 43, layout{w: 200, h: 43, left: 60, right: 139, paneH: 22, bottom: 14}},
		{150, 30, layout{w: 150, h: 30, left: 45, right: 104, paneH: 14, bottom: 9}},
	} {
		if got := layoutFor(c.w, c.h); got != c.want {
			t.Errorf("layoutFor(%d, %d) = %+v, want %+v", c.w, c.h, got, c.want)
		}
	}
}

func TestRowsFillThePane(t *testing.T) {
	for _, c := range []struct {
		name string
		r    row
		left bool
	}{
		{"category", catRow{title: "Passwords and secrets", count: "5/6"}, true},
		{"pack", packRow{name: "base", mark: packOn, count: "3/3"}, true},
		{"tool", toolRow{tool: "1password-safari", mark: "[x]", summary: "1Password for Safari"}, false},
		{"dependency", toolRow{tool: "diff-so-fancy", glyphs: "   └─ ", summary: "diff-so-fancy, the git diff formatter"}, false},
		{"member", memberRow{packMember: packMember{key: "1password-safari"}, summary: "1Password for Safari", status: "selected"}, false},
	} {
		for _, screen := range []int{screenW, 160, 250} {
			lay := layoutFor(screen, screenH)
			w := lay.right - 1
			if c.left {
				w = lay.left - 1
			}
			if got := c.r.render(w, false, -1).width(); got != w {
				t.Errorf("%s at a screen of %d: width %d, want %d", c.name, screen, got, w)
			}
		}
	}
	if got := scaled(nameW, 2*rightRowW); got != 2*nameW {
		t.Errorf("scaled = %d, want %d", got, 2*nameW)
	}
}
