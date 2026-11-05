package main

// texts are the general practice paragraphs. Keep them lowercase with basic
// punctuation, so both input modes can type every character.
var texts = []string{
	//nolint:lll // one paragraph per line
	"the quick gray fox jumps over the lazy dog while a young cat watches from the warm windowsill above. practice a little every day and you will find your hands moving with ease.",
	"keyboard layouts move many common letters onto the strongest keys of the home row, so your fingers stay close to where they rest. graphite does that with a balanced set of common letters near the index.",
	"put this window on one side of the screen and keep the keys of your colemak within easy reach. read the next word before your fingers reach for it, and take short breaks often. don't rush the first words; they will come.",
}

func text(i int) string { return texts[i%len(texts)] }

// graphiteStage is one step of the Graphite course: Name selects it, Hint
// says which fingers it trains, and Text is the drill. Stages only add keys:
// every stage uses its new keys plus the keys of the stages before it.
// Stages before 2c use lowercase letters and spaces only; 2c onward may use
// the apostrophe it introduces, and the final stage adds commas and periods.
// Keep every stage lowercase so both input modes can type it.
type graphiteStage struct {
	Name string
	Hint string
	Text string
}

// graphiteStages trains Graphite finger by finger: home center, then rings
// and pinkies, then the top row up, then the bottom row down, then the
// whole board with Graphite's awkward pairs.
var graphiteStages = []graphiteStage{
	//nolint:lll // one drill per line
	{Name: "1a · home center", Hint: "t s g y h a · index and middle", Text: "a shaggy stag has hasty tags ash tags a gash has sash stash"},
	{Name: "1b · home + r e", Hint: "adds r e · ring fingers", Text: "these three hares share yeast they greet the eager hearers sheer hearts stare"},
	{Name: "1c · full home", Hint: "adds n i · pinkies", Text: "this thirsty thing sings in the rain their high sign shines at night things string grass"},
	{Name: "2a · up d w f o", Hint: "adds d w f o · easy reach up", Text: "with wooden shadows after fresh fish how soft wheat sheafs grow wood foot widow"},
	{Name: "2b · up l u", Hint: "adds l u · ring reach up", Text: "all usual rules allure luna unreal rural lush ultra lose use hues seal serial"},
	{Name: "2c · up b j z", Hint: "adds b j z ' · rare reach up", Text: "buzzing jazz jobs adjust zebra blinds job just jolt fun fuzz dizzy lazy hazy she's isn't"},
	{Name: "3a · down m c k p", Hint: "adds m c k p · reach down", Text: "kim packs cracked mock clocks sheep keep creeping past camphor trees cream dream cheap"},
	{Name: "3b · down q x v", Hint: "adds q x v · rare reach down", Text: "quick quiz vexes max quack box exact vivid envy export extra vortex convex quaint"},
	{Name: "4 · full board", Hint: "whole board · awkward pairs", Text: "the quick brown fox jumps over the lazy dog. school scripts switch swords, things sing, physics hyphens murmur farmer arms."},
}

// graphiteStageNames lists the stage names for the stage Select.
func graphiteStageNames() []string {
	names := make([]string, len(graphiteStages))
	for i, s := range graphiteStages {
		names[i] = s.Name
	}
	return names
}

// graphiteStageIndex returns the index of the named stage, or 0.
func graphiteStageIndex(name string) int {
	for i, s := range graphiteStages {
		if s.Name == name {
			return i
		}
	}
	return 0
}
