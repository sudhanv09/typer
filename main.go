package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// layoutIDOptions, courseOptions, and modeOptions are the Select options in
// the toolbar.
var layoutIDOptions = []string{"Graphite", "Colemak-DH"}
var courseOptions = []string{"General", "Graphite course"}
var modeOptions = []string{"Convert QWERTY", "Direct"}

// app is the state the window shows.
type app struct {
	screen     int
	layoutID   string
	courseID   string
	stageID    string
	mode       string
	keyboardID string
	textNo     int

	typed    []rune // the characters typed so far, converted
	started  bool
	start    time.Time
	finished time.Time // when the text completed, to freeze the stats

	// surface identifies the practice area, which keeps the focus while
	// the toolbar is used.
	surface ui.Handle
	// lastKey records the newest key event the practice area saw, and the
	// kind of input it never received, as an aid while wiring a keyboard.
	lastKey string
}

func (a *app) layout() *Layout {
	if a.layoutID == layoutIDOptions[1] {
		return ColemakDH
	}
	return Graphite
}

// converts reports whether keysyms come from another layout (a laptop's
// QWERTY) instead of the target one (a flashed keyboard).
func (a *app) converts() bool { return a.mode == modeOptions[0] }

// settings keeps the toolbar choices across launches.
type settings struct {
	Layout   string `json:"layout"`
	Course   string `json:"course"`
	Stage    string `json:"stage"`
	Mode     string `json:"mode"`
	Keyboard string `json:"keyboard"`
}

// settingsPath returns settings.json in the user data directory.
func settingsPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// validOption reports whether v is one of options.
func validOption(options []string, v string) bool { return slices.Contains(options, v) }

// applySettings takes the saved choices the options still offer.
func (a *app) applySettings(s settings) {
	if validOption(layoutIDOptions, s.Layout) {
		a.layoutID = s.Layout
	}
	if validOption(courseOptions, s.Course) {
		a.courseID = s.Course
	}
	if graphiteStageIndex(s.Stage) != 0 || s.Stage == graphiteStages[0].Name {
		a.stageID = s.Stage
	}
	if validOption(modeOptions, s.Mode) {
		a.mode = s.Mode
	}
	if validOption(keyboardOptions, s.Keyboard) {
		a.keyboardID = s.Keyboard
	}
}

// currentSettings reads the toolbar choices.
func (a *app) currentSettings() settings {
	return settings{Layout: a.layoutID, Course: a.courseID, Stage: a.stageID, Mode: a.mode, Keyboard: a.keyboardID}
}

// loadSettings reads the saved choices, keeping defaults on any failure.
func (a *app) loadSettings() {
	path, err := settingsPath()
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return
	}
	var s settings
	if json.Unmarshal(data, &s) != nil {
		return
	}
	a.applySettings(s)
}

// saveSettings writes the toolbar choices.
func (a *app) saveSettings() {
	path, err := settingsPath()
	if err != nil {
		return
	}
	data, err := json.MarshalIndent(a.currentSettings(), "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o644)
}

// saveOnChange persists the toolbar choice when its Select changes.
func (a *app) saveOnChange(c *ui.Context, changed bool) {
	if changed {
		a.saveSettings()
		a.restart()
		a.surface.Focus(c)
	}
}

func (a *app) course() bool { return a.courseID == courseOptions[1] }

func (a *app) target() []rune { return []rune(a.text()) }

func (a *app) text() string {
	if a.course() {
		return graphiteStages[graphiteStageIndex(a.stageID)].Text
	}
	return text(a.textNo)
}

func (a *app) done() bool { return len(a.typed) >= len(a.target()) }

func (a *app) restart() {
	a.typed = nil
	a.started, a.start, a.finished = false, time.Time{}, time.Time{}
}

func (a *app) nextText() {
	if a.course() {
		a.stageID = graphiteStages[(graphiteStageIndex(a.stageID)+1)%len(graphiteStages)].Name
		a.saveSettings()
	}
	a.textNo++
	a.restart()
}

// keyChar returns the unshifted character a keys stands for.
func keyChar(key ui.Key) (rune, bool) {
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		return 'a' + rune(key-ui.KeyA), true
	case key >= ui.Key0 && key <= ui.Key9:
		return '0' + rune(key-ui.Key0), true
	}
	switch key {
	case ui.KeySpace:
		return ' ', true
	case ui.KeyMinus:
		return '-', true
	case ui.KeyEqual:
		return '=', true
	case ui.KeyComma:
		return ',', true
	case ui.KeyPeriod:
		return '.', true
	case ui.KeySlash:
		return '/', true
	case ui.KeySemicolon:
		return ';', true
	case ui.KeyQuote:
		return '\'', true
	case ui.KeyBracketLeft:
		return '[', true
	case ui.KeyBracketRight:
		return ']', true
	case ui.KeyBackslash:
		return '\\', true
	case ui.KeyBackquote:
		return '`', true
	}
	return 0, false
}

// charFor derives the character a key press stands for: the unshifted
// character of the keysym, converted by position in Convert mode, then
// case. A chord with Ctrl, Alt or Super is never a character.
func (a *app) charFor(key ui.Key, mods ui.Modifiers) (rune, bool) {
	if mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
		return 0, false
	}
	c, ok := keyChar(key)
	if !ok {
		return 0, false
	}
	if a.converts() {
		if r, mapped := a.layout().At(c); mapped {
			c = r
		}
	}
	return grapheme(c, mods&ui.Shift != 0), true
}

// handleKey takes the keys of the focused practice area as they come.
func (a *app) handleKey(ev ui.InputEvent) bool {
	a.record(ev)

	if ev.Kind != ui.InputKeyDown {
		return false
	}

	key, mods, repeat := ev.Key, ev.Mods, ev.Repeat

	switch key {
	case ui.KeyEscape, ui.KeyTab:
		if mods&(ui.Ctrl|ui.Alt|ui.Super) != 0 {
			return false
		}
		if repeat {
			return true
		}
		if len(a.typed) == 0 {
			a.nextText()
		} else {
			a.restart()
		}
		return true
	case ui.KeyBackspace:
		if mods == 0 && len(a.typed) > 0 && !a.done() {
			a.typed = a.typed[:len(a.typed)-1]
			a.finished = time.Time{}
		}
		return true
	}

	ch, ok := a.charFor(key, mods)
	if !ok {
		return false
	}
	a.typeChar(ch)
	return true
}

// record summarizes a key event into a.lastKey, as an aid while wiring a
// keyboard: it shows what the practice area receives.
func (a *app) record(ev ui.InputEvent) {
	name := func(k ui.Key) string {
		if c, ok := keyChar(k); ok {
			return fmt.Sprintf("%q", c)
		}
		if k == ui.KeySpace {
			return `"space"`
		}
		return fmt.Sprintf("#%d", uint16(k))
	}
	switch ev.Kind {
	case ui.InputKeyDown, ui.InputKeyUp:
		ch, _ := a.charFor(ev.Key, ev.Mods)
		kind := "down"
		if ev.Kind == ui.InputKeyUp {
			kind = "up"
		}
		a.lastKey = fmt.Sprintf("%s key=%s phys=%s mods=%s repeat=%v types=%q", kind, name(ev.Key), name(ev.PhysicalKey), modsName(ev.Mods), ev.Repeat, ch)
	case ui.InputText:
		a.lastKey = fmt.Sprintf("text %q", ev.Text)
	}
}

// modsName spells the modifiers held on a key.
func modsName(m ui.Modifiers) string {
	if m == 0 {
		return "-"
	}
	var b strings.Builder
	add := func(bit ui.Modifiers, name string) {
		if m&bit != 0 {
			if b.Len() > 0 {
				b.WriteByte('+')
			}
			b.WriteString(name)
		}
	}
	add(ui.Shift, "Shift")
	add(ui.Ctrl, "Ctrl")
	add(ui.Alt, "Alt")
	add(ui.Super, "Super")
	if m & ^(ui.Shift|ui.Ctrl|ui.Alt|ui.Super) != 0 {
		if b.Len() > 0 {
			b.WriteByte('+')
		}
		fmt.Fprintf(&b, "mods=%#x", m)
	}
	return b.String()
}

func (a *app) typeChar(ch rune) {
	if a.done() {
		return
	}
	if !a.started {
		a.started, a.start = true, time.Now()
	}
	a.typed = append(a.typed, ch)
	if a.done() {
		a.finished = time.Now()
	}
}

// stats returns the typing pace, the share of typed characters that matched
// so far, and the elapsed time.
func (a *app) stats() (wpm, accuracy float64, elapsed time.Duration) {
	target := a.target()
	correct := 0
	for i, ch := range a.typed {
		if ch == target[i] {
			correct++
		}
	}
	if a.started {
		elapsed = time.Since(a.start)
		if !a.finished.IsZero() {
			elapsed = a.finished.Sub(a.start)
		}
	}
	if elapsed > 0 {
		wpm = float64(correct) / 5 / elapsed.Minutes()
	}
	if n := len(a.typed); n > 0 {
		accuracy = float64(correct) / float64(n) * 100
	}
	return wpm, accuracy, elapsed
}

// practice builds the text with one span per rune: typed characters show as
// they were typed, green when they matched and red when they did not, and
// the caret lights the character to type next.
func (a *app) practice(c *ui.Context) {
	t := c.Theme()
	target := a.target()
	var spans []ui.Span
	for i, ch := range target {
		s := ui.Span{Text: string(ch)}
		switch {
		case i < len(a.typed):
			if a.typed[i] == ch {
				s.Color = t.Success
			} else {
				s.Color = t.InverseText
				s.Background = t.Danger
				s.Radius = 3
			}
		case i == len(a.typed):
			s.Background = t.Selection
		default:
			s.Color = t.TextMuted
		}
		spans = append(spans, s)
	}
	box := ui.Box(c).Fill().Padding(24).Background(t.Surface).Radius(8).
		HandleInput(a.handleKey).Focusable().AutoFocus().Bind(&a.surface)
	box.FocusRing(box.FocusVisible())
	box.Children(func() {
		ui.RichText(c, spans...).FontSize(26).LineHeight(1.7).LetterSpacing(1)
	})
}

func (a *app) modeDescription() string {
	if a.converts() {
		return "The laptop's QWERTY keys are translated into the chosen layout. Shift capitalizes."
	}
	return "Keys already type the chosen layout: a keyboard flashed with it, such as the corne."
}

func (a *app) view(c *ui.Context) {
	if a.layoutID == "" {
		a.layoutID = layoutIDOptions[0]
	}
	if a.courseID == "" {
		a.courseID = courseOptions[0]
	}
	if a.stageID == "" {
		a.stageID = graphiteStages[0].Name
	}
	if a.mode == "" {
		a.mode = modeOptions[0]
	}
	if a.keyboardID == "" {
		a.keyboardID = keyboardOptions[0]
	}
	t := c.Theme()
	ui.Column(c).Fill().Padding(24).Gap(14).Children(func() {
		ui.Tabs(c, &a.screen, "Practice", "Settings")
		if a.screen == 1 {
			a.settings(c)
			return
		}
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "Restart").KeepFocus().Clicked() {
				a.restart()
			}
			if ui.Button(c, "Next").KeepFocus().Clicked() {
				a.nextText()
			}
		})
		description := a.modeDescription()
		if a.course() {
			description = graphiteStages[graphiteStageIndex(a.stageID)].Hint + ". " + description
		}
		ui.Text(c, description).FontSize(13).TextColor(t.TextMuted)

		a.practice(c)
		a.keyboard(c)

		wpm, accuracy, elapsed := a.stats()
		status := "type to begin"
		if a.done() {
			status = "done"
		} else if a.started {
			status = elapsed.Round(time.Second).String()
		}
		ui.Row(c).Gap(18).Children(func() {
			ui.Textf(c, "WPM %.0f", wpm).Width(110)
			ui.Textf(c, "Accuracy %.0f%%", accuracy).Width(150)
			ui.Text(c, status).TextColor(t.TextMuted).Width(90)
		})

		if a.lastKey != "" {
			// Debug while wiring keyboards: shows what the practice area
			// received. Remove once input is proven.
			ui.Text(c, a.lastKey).FontSize(12).TextColor(t.TextMuted)
		}
	})

	// Keep the stats ticking while the text is being typed.
	if a.screen == 0 && a.started && !a.done() {
		c.After(250 * time.Millisecond)
	}
}

// settings builds the dedicated settings screen: layout, course, stage,
// input mode, and keyboard diagram choices persist across launches.
func (a *app) settings(c *ui.Context) {
	t := c.Theme()
	ui.Form(c, func() {
		ui.Field(c, "Layout", func() {
			a.saveOnChange(c, ui.Select(c, &a.layoutID, layoutIDOptions).Changed())
		})
		ui.Field(c, "Course", func() {
			a.saveOnChange(c, ui.Select(c, &a.courseID, courseOptions).Changed())
		})
		if a.course() {
			ui.Field(c, "Stage", func() {
				a.saveOnChange(c, ui.Select(c, &a.stageID, graphiteStageNames()).Changed())
			})
			ui.Text(c, graphiteStages[graphiteStageIndex(a.stageID)].Hint).FontSize(13).TextColor(t.TextMuted)
		}
		ui.Field(c, "Input", func() {
			a.saveOnChange(c, ui.Select(c, &a.mode, modeOptions).Changed())
		})
		ui.Text(c, a.modeDescription()).FontSize(13).TextColor(t.TextMuted)
		ui.Field(c, "Diagram", func() {
			if s := ui.Select(c, &a.keyboardID, keyboardOptions); s.Changed() {
				a.saveSettings()
			}
		})
	})
}

func main() {
	a := &app{}
	mygo.App.WhenReady(func() {
		a.loadSettings()
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "typer",
			Width:     920,
			Height:    620,
			MinWidth:  420,
			MinHeight: 380,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
