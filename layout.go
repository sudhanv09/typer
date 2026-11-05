package main

import "unicode"

// Layout types the characters of an alternative keyboard layout.
//
// Layouts are defined by position over the ANSI main block: the character
// that goes where QWERTY has each key. The rows follow the QWERTY key names
// they sit over, row by row:
//
//	qwertyuiop[]\
//	asdfghjkl;'
//	zxcvbnm,./
type Layout struct {
	name string
	rows [3]string
	// mapping has the character each QWERTY key types, built once by
	// newLayout.
	mapping map[rune]rune
}

// qwertyRows lists the ANSI main block in the same shape as Layout.rows.
var qwertyRows = [3]string{
	"qwertyuiop[]\\",
	"asdfghjkl;'",
	"zxcvbnm,./",
}

func newLayout(name string, row1, row2, row3 string) *Layout {
	l := &Layout{name: name, rows: [3]string{row1, row2, row3}, mapping: map[rune]rune{}}
	for r, qw := range qwertyRows {
		got := l.rows[r]
		if len(got) != len(qw) {
			panic("layout " + name + ": row " + qw + " is defined as " + got)
		}
		for i := range len(qw) {
			l.mapping[rune(qw[i])] = rune(got[i])
		}
	}
	return l
}

// At returns the character l types at the QWERTY position of c, and
// whether l moves c at all.
func (l *Layout) At(c rune) (rune, bool) {
	r, ok := l.mapping[c]
	return r, ok
}

// Row returns one row of l's characters over its QWERTY keys.
func (l *Layout) Row(i int) string { return l.rows[i] }

// Graphite is the rdavison ANSI layout: https://graphite.link.
var Graphite = newLayout("Graphite",
	"bldwz'fouj;=\\",
	"nrtsgyhaei,",
	"qxmcvkp.-/",
)

// ColemakDH is the ANSI Colemak Mod-DH: https://colemakmods.github.io/mod-dh.
var ColemakDH = newLayout("Colemak-DH",
	"qwfpbjluy;[]\\",
	"arstgmneio'",
	"xcdvzkh,./",
)

// grapheme returns the character after conversion and case, so Shift
// capitalizes letters and leaves the rest of a layout's characters as they
// type.
func grapheme(r rune, shift bool) rune {
	if shift {
		return unicode.ToUpper(r)
	}
	return r
}
