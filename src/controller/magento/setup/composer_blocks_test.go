package setup

import (
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/composerpolicy"
)

// Below 2.4.9 Composer refuses the install: web-token/jwt-framework 3.x has
// advisories up to its last release, and below 2.4.8 league/flysystem 1.x/2.x
// does too. 2.4.9 and later resolve. Measured, not guessed (see composerBlocks).
func TestComposerBlocksEveryReleaseBelow249(t *testing.T) {
	for _, v := range []string{"2.4.8", "2.4.8-p1", "2.4.8-p5", "2.4.7", "2.4.7-p10", "2.4.6-p4", "2.4.5", "2.4.2"} {
		if composerBlocks(v) == "" {
			t.Errorf("%s: no warning, and Composer refuses it", v)
		}
	}
	for _, v := range []string{"2.4.9", "2.4.9-p1", "2.4.10", "2.5.0", ""} {
		if why := composerBlocks(v); why != "" {
			t.Errorf("%s: warned %q, and it installs", v, why)
		}
	}
}

// flysystem is named only where it blocks too; jwt-framework everywhere.
func TestComposerBlocksNamesWhatBlocks(t *testing.T) {
	if why := composerBlocks("2.4.8-p3"); !strings.Contains(why, "jwt-framework") || strings.Contains(why, "flysystem") {
		t.Errorf("2.4.8-p3: %q", why)
	}
	if why := composerBlocks("2.4.7"); !strings.Contains(why, "jwt-framework") || !strings.Contains(why, "flysystem") {
		t.Errorf("2.4.7: %q", why)
	}
}

// An edition that refuses --allow-advisory must not suggest it.
func TestComposerBlocksOffersAllowAdvisoryOnlyWhereItIsTaken(t *testing.T) {
	saved := composerpolicy.Refusal
	defer func() { composerpolicy.Refusal = saved }()

	composerpolicy.Refusal = nil
	if why := composerBlocks("2.4.8"); !strings.Contains(why, "--allow-advisory") {
		t.Errorf("open edition, no --allow-advisory offered: %q", why)
	}
	composerpolicy.Refusal = func() string { return "not in this edition" }
	if why := composerBlocks("2.4.8"); strings.Contains(why, "--allow-advisory") {
		t.Errorf("an edition that refuses it still offers --allow-advisory: %q", why)
	}
}
