package render

import (
	"strings"
	"testing"

	"loomcard/internal/draft"
	"loomcard/internal/library"
	"loomcard/internal/weave"
)

// TestColouringADraftWithNoColourOrder covers the draft that says nothing about
// colour. Most drafts do not: a structural draft is a record of how the cloth
// interlaces, and what it is woven in is the weaver's business, so the colour
// orders are optional and are absent far more often than they are present. Asking
// for the coloured drawing of such a draft is an ordinary thing to do, and the
// answer is that there is nothing to colour it with, not that the tool falls over.
func TestColouringADraftWithNoColourOrder(t *testing.T) {
	d, err := library.Load("plain")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if d.Coloured() || d.WarpColours() != nil || d.WeftColours() != nil {
		t.Fatalf("plain weave is the undyed draft and should carry no colour order")
	}
	c, err := weave.Drawdown(d)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}

	drawn, err := Coloured(c, d)
	if err == nil {
		t.Fatalf("a draft with no colour order was drawn in colour:\n%s", drawn)
	}
	if drawn != "" {
		t.Fatalf("a refused drawing handed back %q", drawn)
	}
	for _, want := range []string{"Plain weave", "no colour order", "structure"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%v, want it to mention %q", err, want)
		}
	}
	// The structural drawing of the same cloth is not affected: none of it needs a
	// colour.
	structure := Structure(c)
	for _, want := range []string{"1  #.#.#.#.", "2  .#.#.#.#", "# warp over"} {
		if !strings.Contains(structure, want) {
			t.Fatalf("the structure says nothing about %q:\n%s", want, structure)
		}
	}
	if !strings.Contains(Threading(d), "threading (shaft 2 at the top)") {
		t.Fatalf("the draft cannot be drawn either:\n%s", Threading(d))
	}

	// Half a colour order is no use either, and it is refused the same way whichever
	// half is missing.
	for _, text := range []string{
		"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\nwarp 2 red\n",
		"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\nweft 2 red\n",
	} {
		half, err := draft.ParseString("half.wif", text)
		if err != nil {
			t.Fatalf("Parse: %v", err)
		}
		if half.Coloured() {
			t.Fatalf("a draft with one colour order should not be drawable in colour")
		}
		cloth, err := weave.Drawdown(half)
		if err != nil {
			t.Fatalf("Drawdown: %v", err)
		}
		if _, err := Coloured(cloth, half); err == nil {
			t.Fatalf("a draft with only one colour order was drawn in colour")
		}
	}

	// A draft that does carry both is drawn as before.
	twill, err := library.Load("twill22")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	cloth, err := weave.Drawdown(twill)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	drawn, err = Coloured(cloth, twill)
	if err != nil {
		t.Fatalf("Coloured: %v", err)
	}
	for _, want := range []string{"colours   a=cream b=navy", "1  bbbbaabb", "warp      4 navy, 4 cream"} {
		if !strings.Contains(drawn, want) {
			t.Fatalf("the coloured drawing says nothing about %q:\n%s", want, drawn)
		}
	}
}
