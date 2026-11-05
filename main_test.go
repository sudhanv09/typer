package main

import (
	"testing"
	"unicode"

	"github.com/egoist/mygo/ui"
)

// The view runs without a window in tests, which click and type as a user
// would.

func newApp() *app {
	return &app{
		layoutID:   layoutIDOptions[0],
		courseID:   courseOptions[0],
		stageID:    graphiteStages[0].Name,
		mode:       modeOptions[0],
		keyboardID: keyboardOptions[0],
	}
}

// run builds the view once in a taller window.
func run(a *app) *ui.Tester {
	return ui.NewTester(a.view, 920, 620)
}

// keyOf returns how a keyboard types r: the keysym key and its mods.
func keyOf(r rune) (ui.Key, ui.Modifiers) {
	switch {
	case r >= 'a' && r <= 'z':
		return ui.KeyA + ui.Key(r-'a'), 0
	case r >= 'A' && r <= 'Z':
		return ui.KeyA + ui.Key(r-'A'), ui.Shift
	case r >= '0' && r <= '9':
		return ui.Key0 + ui.Key(r-'0'), 0
	}
	switch r {
	case ' ':
		return ui.KeySpace, 0
	case '-':
		return ui.KeyMinus, 0
	case '=':
		return ui.KeyEqual, 0
	case ',':
		return ui.KeyComma, 0
	case '.':
		return ui.KeyPeriod, 0
	case '/':
		return ui.KeySlash, 0
	case ';':
		return ui.KeySemicolon, 0
	case '\'':
		return ui.KeyQuote, 0
	case '[':
		return ui.KeyBracketLeft, 0
	case ']':
		return ui.KeyBracketRight, 0
	case '\\':
		return ui.KeyBackslash, 0
	case '`':
		return ui.KeyBackquote, 0
	}
	panic("keyOf: no key types " + string(r))
}

// qKeyOf returns how a QWERTY keyboard types r on layout l, and whether
// the layout does type it.
func qKeyOf(l *Layout, r rune) (ui.Key, ui.Modifiers, bool) {
	for i := range qwertyRows {
		row, qw := l.Row(i), qwertyRows[i]
		for j := range row {
			if rune(row[j]) == r {
				key, _ := keyOf(rune(qw[j]))
				return key, 0, true
			}
		}
	}
	return 0, 0, false
}

func press(t *ui.Tester, a *app, want string) {
	for _, r := range []rune(want) {
		key, mods, ok := qKeyOf(a.layout(), r)
		if !ok {
			key, mods = keyOf(r)
		}
		t.Key(mods, key)
	}
}

func equalRuns(t *testing.T, name string, got, want []rune) {
	t.Helper()
	if string(got) != string(want) {
		t.Errorf("%s = %q, want %q", name, string(got), string(want))
	}
}

func TestLayoutMappings(t *testing.T) {
	for _, have := range []struct {
		l *Layout
		c rune
		r rune
	}{
		{Graphite, 'q', 'b'}, {Graphite, 'w', 'l'}, {Graphite, 'y', '\''},
		{Graphite, '[', ';'}, {Graphite, ';', 'i'}, {Graphite, '\'', ','},
		{Graphite, 'z', 'q'}, {Graphite, '.', '-'},
		{ColemakDH, 'e', 'f'}, {ColemakDH, 't', 'b'}, {ColemakDH, 'h', 'm'},
		{ColemakDH, ';', 'o'}, {ColemakDH, '\'', '\''}, {ColemakDH, 'z', 'x'},
		{ColemakDH, 'b', 'z'}, {ColemakDH, 'm', 'h'},
	} {
		if r, ok := have.l.At(have.c); !ok || r != have.r {
			t.Errorf("%s.At(%q) = (%q, %v), want %q", have.l.name, have.c, r, ok, have.r)
		}
	}
	if _, ok := Graphite.At('é'); ok {
		t.Errorf("Graphite.At('é') mapped an unmapped key")
	}
}

func TestEveryTextIsTypeable(t *testing.T) {
	all := append([]string{}, texts...)
	for _, s := range graphiteStages {
		all = append(all, s.Text)
	}
	for i, s := range all {
		for _, r := range s {
			if r == ' ' {
				continue
			}
			for _, l := range []*Layout{Graphite, ColemakDH} {
				if _, _, ok := qKeyOf(l, r); !ok {
					t.Errorf("text %d: %s cannot type %q", i, l.name, r)
				}
			}
		}
	}
}

func TestGraphiteCourseStagesAddKeys(t *testing.T) {
	// newKeys lists the keys each stage introduces; every stage may only
	// use the space, its new keys, and keys from earlier stages.
	newKeys := []string{"tsgyha", "re", "ni", "dwfo", "lu", "bjz'", "mckp", "qxv", ",."}
	if len(newKeys) != len(graphiteStages) {
		t.Fatalf("newKeys covers %d stages, want %d", len(newKeys), len(graphiteStages))
	}
	allowed := map[rune]bool{' ': true}
	for i, s := range graphiteStages {
		for _, r := range newKeys[i] {
			allowed[r] = true
		}
		for _, r := range s.Text {
			if r = unicode.ToLower(r); !allowed[r] {
				t.Errorf("stage %d %q: %q not introduced yet or in an earlier stage", i, s.Name, r)
			}
		}
	}
}

func TestGraphiteCourseTextAndNext(t *testing.T) {
	a := newApp()
	a.courseID = courseOptions[1]
	a.stageID = graphiteStages[0].Name
	if a.text() != graphiteStages[0].Text {
		t.Fatalf("course text = %q, want stage 0", a.text())
	}
	a.nextText()
	if got := graphiteStageIndex(a.stageID); got != 1 {
		t.Fatalf("stage after Next = %d, want 1", got)
	}
	if a.text() != graphiteStages[1].Text {
		t.Fatalf("course text after Next = %q, want stage 1", a.text())
	}
}

func TestCourseSelectShowsStageHint(t *testing.T) {
	a := newApp()
	a.courseID = courseOptions[1]
	a.stageID = graphiteStages[0].Name
	a.screen = 1
	tt := run(a)
	if !tt.HasText(graphiteStages[0].Hint) {
		t.Errorf("stage hint missing, texts %q", tt.Texts())
	}
	if !tt.HasText("Course") || !tt.HasText("Layout") || !tt.HasText("Diagram") {
		t.Errorf("settings fields missing, texts %q", tt.Texts())
	}
}

func TestPracticeTabHidesSettings(t *testing.T) {
	a := newApp()
	tt := run(a)
	if !tt.HasText("Practice") || !tt.HasText("Settings") {
		t.Fatalf("tabs missing, texts %q", tt.Texts())
	}
	if !tt.HasText("Restart") {
		t.Errorf("practice controls missing on practice tab, texts %q", tt.Texts())
	}
	a.screen = 1
	tt.Frame()
	if tt.HasText("Restart") {
		t.Errorf("practice controls visible on settings tab, texts %q", tt.Texts())
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	a := newApp()
	a.layoutID = layoutIDOptions[1]
	a.courseID = courseOptions[1]
	a.stageID = graphiteStages[3].Name
	a.mode = modeOptions[1]
	a.keyboardID = keyboardOptions[1]
	got := a.currentSettings()
	b := newApp()
	b.applySettings(got)
	if b.layoutID != a.layoutID || b.courseID != a.courseID || b.stageID != a.stageID || b.mode != a.mode || b.keyboardID != a.keyboardID {
		t.Errorf("settings round trip = %+v, want %+v", b.currentSettings(), got)
	}
	bad := newApp()
	bad.applySettings(settings{Layout: "Dvorak", Course: "Speed run", Stage: "9 · everything", Mode: "Mental", Keyboard: "Planck"})
	if bad.layoutID != layoutIDOptions[0] || bad.courseID != courseOptions[0] || bad.stageID != graphiteStages[0].Name || bad.mode != modeOptions[0] || bad.keyboardID != keyboardOptions[0] {
		t.Errorf("bad settings leaked in: %+v", bad.currentSettings())
	}
}

func TestConvertTyping(t *testing.T) {
	a := newApp()
	tt := run(a)
	press(tt, a, "b")
	equalRuns(t, "typed", a.typed, []rune("b"))
	// A shifted QWERTY key capitalizes its layout character.
	tt.Key(ui.Shift, ui.KeyQ)
	equalRuns(t, "typed after shift", a.typed, []rune("bB"))
	// A non-letter layout character keeps its shape shifted.
	tt.Key(ui.Shift, ui.KeyY)
	equalRuns(t, "typed after shifted quote key", a.typed, []rune("bB'"))
	if got := tt.Texts(); len(got) == 0 {
		t.Fatalf("no texts in the frame")
	}
}

func TestConvertTypingColemak(t *testing.T) {
	a := newApp()
	a.layoutID = layoutIDOptions[1]
	tt := run(a)
	tt.Key(0, ui.KeyE)
	tt.Key(0, ui.KeyT)
	tt.Key(0, ui.KeySemicolon)
	equalRuns(t, "typed colemak", a.typed, []rune("fbo"))
}

func TestDirectTyping(t *testing.T) {
	a := newApp()
	a.mode = modeOptions[1]
	tt := run(a)
	for _, r := range "graphite" {
		key, mods := keyOf(r)
		tt.Key(mods, key)
	}
	equalRuns(t, "typed direct", a.typed, []rune("graphite"))
}

func TestBackspaceAndRestart(t *testing.T) {
	a := newApp()
	tt := run(a)
	press(tt, a, "the")
	equalRuns(t, "typed", a.typed, []rune("the"))
	tt.Key(0, ui.KeyBackspace)
	equalRuns(t, "typed after backspace", a.typed, []rune("th"))

	first := a.textNo
	tt.Key(0, ui.KeyEscape) // with progress, Esc restarts the same text
	if a.textNo != first || len(a.typed) != 0 {
		t.Errorf("restart kept text %d and typed %q", a.textNo, string(a.typed))
	}
	tt.Key(0, ui.KeyTab) // with no progress, Tab moves to the next text
	if a.textNo == first || len(a.typed) != 0 {
		t.Errorf("Tab on an empty start kept text %d and typed %q", a.textNo, string(a.typed))
	}
}

func TestChordsDoNotType(t *testing.T) {
	a := newApp()
	tt := run(a)
	tt.Key(ui.Ctrl, ui.KeyC)
	tt.Key(ui.Alt, ui.KeyQ)
	tt.Key(ui.Super, ui.KeyX)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyF5)
	if len(a.typed) != 0 {
		t.Errorf("chords typed %q", string(a.typed))
	}
}

func TestCompletingTextFreezes(t *testing.T) {
	a := newApp()
	a.textNo = 1
	tt := run(a)
	press(tt, a, a.text())
	if !a.done() {
		t.Fatalf("a full text is not done")
	}
	correct := len(a.typed)
	_, _, _ = a.stats()
	// Extra keys after the end change nothing.
	tt.Key(0, ui.KeyY)
	tt.Key(0, ui.KeyBackspace)
	if len(a.typed) != correct {
		t.Errorf("typing after the end kept %d characters untouchable", correct)
	}
	if !tt.HasText("done") {
		t.Errorf("no done status after completing, texts %q", tt.Texts())
	}
	// Restart clears.
	tt.Key(0, ui.KeyEscape)
	if a.done() {
		t.Errorf("restart after done did not clear")
	}
}

func TestButtonsRestartAndNext(t *testing.T) {
	a := newApp()
	tt := run(a)
	press(tt, a, "hello")
	if err := tt.Click("Restart"); err != nil {
		t.Fatal(err)
	}
	if len(a.typed) != 0 {
		t.Errorf("Restart kept %d typed characters", len(a.typed))
	}
	first := a.textNo
	if err := tt.Click("Next"); err != nil {
		t.Fatal(err)
	}
	if a.textNo == first || len(a.typed) != 0 {
		t.Errorf("Next kept text %d and typed %q", a.textNo, string(a.typed))
	}
	if !tt.HasText("WPM") {
		t.Errorf("stats row missing, texts %q", tt.Texts())
	}
}

func TestModeDescriptionFollowsMode(t *testing.T) {
	a := newApp()
	tt := run(a)
	if !tt.HasText("translated") {
		t.Errorf("convert description missing, texts %q", tt.Texts())
	}
	a.mode = modeOptions[1]
	tt.Frame()
	if tt.HasText("translated") {
		t.Errorf("direct description shows the convert text")
	}
}

func TestEveryTextCharHasAKey(t *testing.T) {
	for _, l := range []*Layout{Graphite, ColemakDH} {
		for name, keys := range map[string][]keyCap{
			"qwerty": qwertyKeys(l),
			"corne":  corneKeys(l),
		} {
			have := map[rune]bool{}
			for _, k := range keys {
				if k.char != 0 {
					have[k.char] = true
				}
			}
			for i, s := range texts {
				for _, r := range s {
					if !have[unicode.ToLower(r)] {
						t.Errorf("%s %s: text %d: no key types %q", l.name, name, i, r)
					}
				}
			}
		}
	}
}

func TestKeyboardFollowsSelection(t *testing.T) {
	a := newApp()
	tt := run(a)
	if tt.HasText("Bksp") {
		t.Errorf("qwerty keyboard shows corne keys")
	}
	if tt.HasText("Ctrl") {
		t.Errorf("qwerty keyboard shows corne modifiers")
	}
	a.keyboardID = keyboardOptions[1]
	tt.Frame()
	if !tt.HasText("Ctrl") || !tt.HasText("Bksp") {
		t.Errorf("corne keyboard missing keys, texts %q", tt.Texts())
	}
}
