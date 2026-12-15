package trim_test

import (
	"strings"
	"testing"

	"github.com/lumaworkshop/luma-vox/internal/trim"
)

func TestTrim(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		// The examples in docs/design/clean-text-options.md.
		{"This is round three. Luma Command.", "This is round three."},
		{"How are you? Luma over.", "How are you?"},
		{"Hi there, luma over.", "Hi there."},
		{"Okay. Lumba Command, Lumba Command.", "Okay."},
		{"What's going on with you, Luma Over? Luma Over.", "What's going on with you?"},
		{"Welcome to the jungle, Luma Over.", "Welcome to the jungle."},
		{"How are you, Luma over?", "How are you?"},
		{"How are you, Luma over? Luma over.", "How are you?"},
		{"Welcome to the jungle, Luma Over. Next.", "Welcome to the jungle, Luma Over. Next."},
		{"The game is over.", "The game is over."},
		{"Luma over is the alias I chose.", "Luma over is the alias I chose."},

		// Seen in phase 1.
		{"This is the twelfth round. Luna Command. Luna Command.", "This is the twelfth round."},
		{"Hello, how are you? Luma Command.", "Hello, how are you?"},

		// Edges.
		{"Hi there, luma over", "Hi there"},
		{"luma over", ""},
		{"Hi there, luma shutdown.", "Hi there."},
		{"Luma over. Luma command.", ""},
		{"", ""},
		{"Stop now! Luma over.", "Stop now!"},
		{"Stop now, luma over!", "Stop now!"},
		{"Done. luma-over.", "Done."},
		{"Done.  Luma   over .  ", "Done."},
		{"Done. Luma over.\n", "Done.\n"},
		{"Game over.", "Game over."},
		{"Puma over.", ""},                 // one letter from luma: trimmed
		{"Lumbago over.", "Lumbago over."}, // too far from luma
		{"I command.", "I command."},
		{"Luma command, then more text", "Luma command, then more text"},
		{"Ça va? Luma over.", "Ça va?"},

		// Odd case and extra punctuation.
		{"What is going on with you, LUMA Over? luma Over.", "What is going on with you?"},
		{"Really, Luma OVer?? Luma Over...", "Really??"},
		{"Really? Luma OVer?? Luma Over...", "Really?"},
		{"Wait... Luma over?!", "Wait..."},
		{"Wait, luma over?!", "Wait?!"},
		{"Fine!!! LUMA OVER!!!", "Fine!!!"},
		{"Hmm, Luma Over…", "Hmm…"},
		{"Done. Luma over ?", "Done."},
		{`"Quoted." Luma over.`, `"Quoted."`},
		{`He said "hi", luma over.`, `He said "hi".`},
		{"(An aside.) Luma over.", "(An aside.)"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := (trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords, NearMisses: true}).Trim(tt.in); got != tt.want {
				t.Errorf("Trim(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// A short trigger word allows only one letter of difference, so it doesn't
// match unrelated short words.
func TestTrimShortTrigger(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"Hello. Vox over.", "Hello."},
		{"Hello. Box over.", "Hello."},
		{"Turn it over.", "Turn it over."},
		{"The ox over.", "The ox over."},
	}
	for _, tt := range tests {
		if got := (trim.Rule{Triggers: []string{"vox"}, EndWords: trim.EndWords, NearMisses: true}).Trim(tt.in); got != tt.want {
			t.Errorf("Trim(%q, vox) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTrimLongTrigger(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"Hello. Switchboard over.", "Hello."},
		{"Hello. Switch board over.", "Hello. Switch board over."}, // two words: needs an alias
		{"Hello. Switchbored over.", "Hello."},
		{"Hello. Switches over.", "Hello. Switches over."},
	}
	for _, tt := range tests {
		if got := (trim.Rule{Triggers: []string{"switchboard"}, EndWords: trim.EndWords, NearMisses: true}).Trim(tt.in); got != tt.want {
			t.Errorf("Trim(%q, switchboard) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestTrimAliases(t *testing.T) {
	t.Parallel()
	triggers := []string{"luma", "looma"}
	tests := []struct {
		in, want string
	}{
		{"Done. Looma over.", "Done."},
		{"Done. Loomah over.", "Done."}, // a near-miss of the alias
		{"Done. Luma over.", "Done."},
		{"Done. Lumaover.", "Done. Lumaover."},
	}
	for _, tt := range tests {
		if got := (trim.Rule{Triggers: triggers, EndWords: trim.EndWords, NearMisses: true}).Trim(tt.in); got != tt.want {
			t.Errorf("Trim(%q, %v) = %q, want %q", tt.in, triggers, got, tt.want)
		}
	}
	if got := (trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords, NearMisses: true}).Trim("Done. Looma over."); got != "Done. Looma over." {
		t.Errorf("without the alias, Trim = %q, want it unchanged", got)
	}
}

// When a phrase ended the dictation, its first word may be transcribed as
// anything; the phrase standing apart from the sentence is the evidence.
func TestMisheardEnding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"This is test number three. Boomer over.", "This is test number three."},
		{"This is test number three. Uma over.", "This is test number three."},
		{"Welcome to the jungle, Boomer over.", "Welcome to the jungle."},
		{"How are you? Boomer over.", "How are you?"},
		{"Boomer over.", ""},
		{"Game over. Boomer over.", "Game over."},                                    // only the last phrase is loosened
		{"Done. Luna over. Boomer over.", "Done."},                                   // an earlier phrase still counts if like the trigger
		{"We played until the game was over.", "We played until the game was over."}, // not apart, not like the trigger
		{"I said it again, Luma over.", "I said it again."},
		{"Lumbago over.", ""}, // own sentence: removed when a phrase ended dictation
		{"The meeting is over", "The meeting is over"},
		{"Done. Luma ova.", "Done. Luma ova."}, // the last word must be over or command
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := (trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords, NearMisses: true, MisheardEnding: true}).Trim(tt.in); got != tt.want {
				t.Errorf("MisheardEnding Trim(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Without MisheardEnding, a phrase must start with a trigger word.
func TestTrimWithoutMisheardEnding(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"This is test number three. Boomer over.", "Welcome to the jungle, Boomer over."} {
		if got := (trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords, NearMisses: true}).Trim(in); got != in {
			t.Errorf("Trim(%q) = %q, want it unchanged", in, got)
		}
	}
}

func TestTrimWithoutNearMisses(t *testing.T) {
	t.Parallel()
	r := trim.Rule{Triggers: []string{"luma"}, EndWords: trim.EndWords}
	for in, want := range map[string]string{
		"Done. Luna over.": "Done. Luna over.",
		"Done. Luma over.": "Done.",
		"Done. LUMA over.": "Done.",
	} {
		if got := r.Trim(in); got != want {
			t.Errorf("Trim(%q) without near-misses = %q, want %q", in, got, want)
		}
	}
}

func TestApplySaysWhatItRemoved(t *testing.T) {
	t.Parallel()
	r := trim.Rule{Triggers: []string{"luma", "uma"}, EndWords: trim.EndWords, NearMisses: true, MisheardEnding: true}
	tests := []struct {
		in, removed, by, tail string
	}{
		{"This is test number three. Boomer over.", "Boomer over.", "misheard-ending", "three. Boomer over."},
		{"How are you, Luna over? Luma over.", "Luna over? Luma over.", "near-miss,trigger", "over? Luma over."},
		{"Done. Uma over.\n", "Uma over.", "alias", "Done. Uma over."},
		{"Welcome to the jungle Boomer over.", "", "", "jungle Boomer over."},
		{"Over.", "", "", "Over."},
		{"", "", "", ""},
	}
	for _, tt := range tests {
		res := r.Apply(tt.in)
		if res.Removed != tt.removed || strings.Join(res.By, ",") != tt.by || res.Tail != tt.tail {
			t.Errorf("Apply(%q) removed %q by %q tail %q; want %q by %q tail %q",
				tt.in, res.Removed, strings.Join(res.By, ","), res.Tail, tt.removed, tt.by, tt.tail)
		}
		if res.Text != r.Trim(tt.in) {
			t.Errorf("Apply(%q).Text = %q, Trim = %q", tt.in, res.Text, r.Trim(tt.in))
		}
	}
}
