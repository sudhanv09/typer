package main

import (
	"unicode"

	"github.com/egoist/mygo/ui"
)

// keyboardOptions are the physical keyboards the diagram can show.
var keyboardOptions = []string{"QWERTY", "Corne"}

// keyCap is one key of the diagram, placed in key units from its top left.
// char is the character the key types, or 0 for a modifier.
type keyCap struct {
	label      string
	char       rune
	x, y, w, h float32
}

const (
	// keyPitch is one key unit in DIPs; the gap between caps is the room
	// the pitch leaves around them.
	keyPitch = 40
	keyGap   = 4
)

// qwertyKeys lays the layout's characters over an ANSI main block: the
// home row starts a quarter key in, and the bottom row three quarters.
func qwertyKeys(l *Layout) []keyCap {
	offsets := [3]float32{0, 0.25, 0.75}
	var keys []keyCap
	for r, row := range qwertyRows {
		for i := range len(row) {
			ch, _ := l.At(rune(row[i]))
			keys = append(keys, keyCap{
				label: string(ch),
				char:  ch,
				x:     offsets[r] + float32(i),
				y:     float32(r),
				w:     1,
				h:     1,
			})
		}
	}
	keys = append(keys, keyCap{label: "Space", char: ' ', x: 3.5, y: 3.25, w: 5, h: 1})
	return keys
}

// corneKeys lays the layout's characters over a Corne: two halves of 3×6
// column-staggered keys and three thumb keys each, at their QMK positions.
// The left outer column holds modifiers, and the right one the extra
// punctuation positions the keymap adds, which type the character of the
// ANSI key the row drops.
func corneKeys(l *Layout) []keyCap {
	at := func(c rune) string {
		ch, _ := l.At(c)
		return string(ch)
	}
	keys := make([]keyCap, 0, 43)
	charOf := func(label string) rune {
		if r := []rune(label); len(r) == 1 {
			return r[0]
		}
		return 0
	}
	add := func(label string, ch rune, x, y, w, h float32) {
		keys = append(keys, keyCap{label: label, char: ch, x: x, y: y, w: w, h: h})
	}

	rows := [3][2][]string{
		{
			{"Tab", at('q'), at('w'), at('e'), at('r'), at('t')},
			{at('y'), at('u'), at('i'), at('o'), at('p'), at('[')},
		},
		{
			{"Ctrl", at('a'), at('s'), at('d'), at('f'), at('g')},
			{at('h'), at('j'), at('k'), at('l'), at(';'), at('\'')},
		},
		{
			{"Shift", at('z'), at('x'), at('c'), at('v'), at('b')},
			{at('n'), at('m'), at(','), at('.'), at('/'), "Esc"},
		},
	}
	// Column stagger from outer to inner on each half, in key units.
	leftY := [3][6]float32{
		{0.3, 0.3, 0.1, 0, 0.1, 0.2},
		{1.3, 1.3, 1.1, 1, 1.1, 1.2},
		{2.3, 2.3, 2.1, 2, 2.1, 2.2},
	}
	rightY := [3][6]float32{
		{0.2, 0.1, 0, 0.1, 0.3, 0.3},
		{1.2, 1.1, 1, 1.1, 1.3, 1.3},
		{2.2, 2.1, 2, 2.1, 2.3, 2.3},
	}
	for r := range rows {
		for i, label := range rows[r][0] {
			add(label, charOf(label), float32(i), leftY[r][i], 1, 1)
		}
		for i, label := range rows[r][1] {
			add(label, charOf(label), float32(9+i), rightY[r][i], 1, 1)
		}
	}
	add("Gui", 0, 4, 3.7, 1, 1)
	add("Fn", 0, 5, 3.7, 1, 1)
	add("Space", ' ', 6, 3.2, 1, 1.5)
	add("Enter", 0, 8, 3.2, 1, 1.5)
	add("Bksp", 0, 9, 3.7, 1, 1)
	add("Alt", 0, 10, 3.7, 1, 1)
	return keys
}

// nextChar returns the character to type next, lowercased so a shifted
// target still finds its key on the diagram.
func (a *app) nextChar() (rune, bool) {
	target := a.target()
	if len(a.typed) >= len(target) {
		return 0, false
	}
	return unicode.ToLower(target[len(a.typed)]), true
}

// keyboard shows what each key of the chosen physical keyboard types under
// the chosen layout, with the key to press next highlighted.
func (a *app) keyboard(c *ui.Context) {
	t := c.Theme()
	keys := qwertyKeys(a.layout())
	if a.keyboardID == keyboardOptions[1] {
		keys = corneKeys(a.layout())
	}
	next, typing := a.nextChar()

	var width, height float32
	for _, k := range keys {
		width = max(width, (k.x+k.w)*keyPitch)
		height = max(height, (k.y+k.h)*keyPitch)
	}
	ui.Box(c).Width(width - keyGap).Height(height - keyGap).AlignSelf(ui.Center).Children(func() {
		for _, k := range keys {
			mod := len([]rune(k.label)) > 1
			size := float32(16)
			color := t.Text
			if mod {
				size, color = 11, t.TextMuted
			}
			background, border := t.Surface, t.Border
			if typing && k.char == next {
				background, border, color = t.Accent, t.Accent, t.AccentText
			}
			ui.Box(c).Absolute().
				Left(k.x*keyPitch).Top(k.y*keyPitch).
				Size(k.w*keyPitch-keyGap, k.h*keyPitch-keyGap).
				Background(background).BorderWidth(1).BorderColor(border).Radius(5).
				Justify(ui.Center).AlignItems(ui.Center).
				Children(func() {
					ui.Text(c, k.label).FontSize(size).TextColor(color)
				})
		}
	})
}
