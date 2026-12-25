package setup

import (
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/helper/composerpolicy"
)

// Below 2.4.9 Composer refuses the install: web-token/jwt-framework 3.x has
// advisories up to its last release, and below 2.4.8 league/flysystem 1.x/2.x
// does too. 2.4.9 needs predis/predis 2.x, which advisories cover too. 2.4.10
// requires predis ^3.5 and resolves. Measured, not guessed (see composerBlocks).
func TestComposerBlocksEveryReleaseBelow2410(t *testing.T) {
	for _, v := range []string{"2.4.9", "2.4.9-p1", "2.4.8", "2.4.8-p1", "2.4.8-p5", "2.4.7", "2.4.7-p10", "2.4.6-p4", "2.4.5", "2.4.2"} {
		if composerBlocks(v) == "" {
			t.Errorf("%s: no warning, and Composer refuses it", v)
		}
	}
	for _, v := range []string{"2.4.10", "2.4.10-alpha1", "2.5.0", ""} {
		if why := composerBlocks(v); why != "" {
			t.Errorf("%s: warned %q, and it installs", v, why)
		}
	}
}

// Each warning names the package that blocks that release and no other.
func TestComposerBlocksNamesWhatBlocks(t *testing.T) {
	if why := composerBlocks("2.4.9"); !strings.Contains(why, "predis/predis") || strings.Contains(why, "jwt-framework") {
		t.Errorf("2.4.9: %q", why)
	}
	if why := composerBlocks("2.4.8-p3"); !strings.Contains(why, "jwt-framework") || strings.Contains(why, "flysystem") || strings.Contains(why, "predis") {
		t.Errorf("2.4.8-p3: %q", why)
	}
	if why := composerBlocks("2.4.7"); !strings.Contains(why, "jwt-framework") || !strings.Contains(why, "flysystem") {
		t.Errorf("2.4.7: %q", why)
	}
}

// Every release is blocked now, so no warning may send the reader to one that
// is: the old "choose 2.4.9 or later" became wrong when predis was covered.
func TestComposerBlocksRecommendsNoReleaseThatIsAlsoBlocked(t *testing.T) {
	for _, v := range []string{"2.4.9", "2.4.8", "2.4.7"} {
		if why := composerBlocks(v); strings.Contains(why, "choose 2.4.9") {
			t.Errorf("%s: recommends 2.4.9, which Composer refuses too: %q", v, why)
		}
	}
}

// The flag in the hint names no id. For 2.4.9 it gave the two of 2026-12-10,
// and on 2026-12-25 two new advisories made that a command that fails. One id
// short and Composer refuses, so the reader takes them from Composer.
func TestTheHintedFlagNamesNoAdvisory(t *testing.T) {
	saved := composerpolicy.Refusal
	defer func() { composerpolicy.Refusal = saved }()
	composerpolicy.Refusal = nil

	for _, v := range []string{"2.4.9", "2.4.8", "2.4.7"} {
		why := composerBlocks(v)
		_, flag, found := strings.Cut(why, "--allow-advisory")
		if !found || !strings.Contains(why, "the advisories Composer names") {
			t.Errorf("%s: the hint does not say where the ids come from: %q", v, why)
		}
		for _, prefix := range []string{"PKSA-", "CVE-", "GHSA-"} {
			if strings.Contains(flag, prefix) {
				t.Errorf("%s: the hinted flag names an id, which goes stale: %q", v, flag)
			}
		}
	}
}

// An edition that refuses --allow-advisory must not suggest it.
func TestComposerBlocksOffersAllowAdvisoryOnlyWhereItIsTaken(t *testing.T) {
	saved := composerpolicy.Refusal
	defer func() { composerpolicy.Refusal = saved }()

	for _, v := range []string{"2.4.8", "2.4.9"} {
		composerpolicy.Refusal = nil
		if why := composerBlocks(v); !strings.Contains(why, "--allow-advisory") {
			t.Errorf("%s: open edition, no --allow-advisory offered: %q", v, why)
		}
		composerpolicy.Refusal = func() string { return "not in this edition" }
		if why := composerBlocks(v); strings.Contains(why, "--allow-advisory") {
			t.Errorf("%s: an edition that refuses it still offers --allow-advisory: %q", v, why)
		}
	}
}
