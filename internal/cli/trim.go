package cli

import (
	"fmt"
	"io"

	"github.com/lumaworkshop/luma-vox/internal/trim"
)

// The trimming settings (ADR-0026, ADR-0031). Smart trim is what people turn
// on and off: it sets the default for each behaviour that trims a phrase
// heard as something other than the trigger word, and each behaviour's own
// setting wins over it.
const (
	smartTrimVar          = "VOX_SMART_TRIM"
	trimNearMissesVar     = "VOX_TRIM_NEAR_MISSES"
	trimMisheardEndingVar = "VOX_TRIM_MISHEARD_ENDING"
	endedByPhraseFlag     = "ended-by-phrase"
)

// defaultSmartTrim is whether smart trim is on unless set otherwise.
const defaultSmartTrim = true

// ruleFor is the trim rule for triggers from the settings. endedByPhrase says
// a spoken phrase is known to have ended the dictation, without which the
// misheard ending is never trimmed.
func ruleFor(d deps, triggers []string, endedByPhrase bool) (trim.Rule, error) {
	smart, err := onOff(d, smartTrimVar, defaultSmartTrim)
	if err != nil {
		return trim.Rule{}, err
	}
	nearMisses, err := onOff(d, trimNearMissesVar, smart)
	if err != nil {
		return trim.Rule{}, err
	}
	misheardEnding, err := onOff(d, trimMisheardEndingVar, smart)
	if err != nil {
		return trim.Rule{}, err
	}
	return trim.Rule{
		Triggers:       triggers,
		EndWords:       trim.EndWords,
		NearMisses:     nearMisses,
		MisheardEnding: misheardEnding && endedByPhrase,
	}, nil
}

// maxTrimInput bounds how much text vox trim reads: far more than any
// dictation, so a mistaken pipe can't make it read forever.
const maxTrimInput = 1 << 20

// runTrim reads dictated text on standard input and writes it to standard
// output with Vox's phrases removed from the end (ADR-0026).
func runTrim(d deps, flag string, aliasFlags []string, endedByPhrase bool) error {
	trigger, err := triggerFor(d, flag)
	if err != nil {
		return err
	}
	aliases, err := aliasesFor(d, aliasFlags)
	if err != nil {
		return err
	}
	if d.interactive() {
		return &refusal{
			message: message{
				heading: "vox trim reads text on standard input",
				detail:  []string{"nothing was piped in"},
				leadIn:  "Try it with",
				command: `echo "How are you? Luma over." | vox trim`,
			},
			code: exitCouldNotRun,
		}
	}
	in, err := io.ReadAll(io.LimitReader(d.stdin, maxTrimInput))
	if err != nil {
		return err
	}
	rule, err := ruleFor(d, append([]string{trigger}, aliases...), endedByPhrase)
	if err != nil {
		return err
	}
	out := rule.Trim(string(in))
	fmt.Fprint(d.stdout, out)
	if d.record != nil {
		d.record.Outcome = "Trimmed"
		d.record.Details = []string{fmt.Sprintf("removed %d characters", len([]rune(string(in)))-len([]rune(out)))}
	}
	return nil
}
