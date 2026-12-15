// Package trim removes Vox's phrases from the end of dictated text (ADR-0026).
//
// The phrase that ends dictation is heard by the dictation tool too, so it is
// typed at the end of the text, often misheard. Trim removes it, and repeats
// while the end is still such a phrase, keeping the punctuation that ended
// the sentence it was in. It never changes anything before the end.
package trim

import (
	"strings"
	"unicode"
)

// EndWords are the last words of the phrases that end dictation: <trigger>
// command, its alias <trigger> over, <trigger> shutdown, which runs vox off,
// and <trigger> suspend.
var EndWords = []string{"command", "over", "shutdown", "suspend"}

// terminal is punctuation that ends a sentence.
const terminal = ".?!…"

// closers may follow a sentence's ending, as in "Quoted." or (aside.).
const closers = "\"'”’»)]"

// dangling is punctuation left hanging when the phrase after it is removed.
const dangling = ",;:-–—"

// Rule says which phrases Trim removes from the end of text: each a trigger
// word or one of its aliases followed by one of EndWords, and, when turned
// on, the looser forms below (ADR-0026, ADR-0031).
type Rule struct {
	// Triggers holds the trigger word and its aliases.
	Triggers []string

	// EndWords are the words that end a phrase, usually EndWords.
	EndWords []string

	// NearMisses also counts a word a letter or two from a trigger word, such
	// as "Luna" for "luma".
	NearMisses bool

	// MisheardEnding also removes the last phrase whatever its first word was
	// transcribed as, such as "Boomer over", if the phrase stands apart from
	// the sentence before it: its own sentence, the start of the text, or set
	// off by a comma, semicolon, colon or dash. Set it only when a spoken
	// phrase is known to have ended the dictation, so the last two words are
	// known to be a phrase. Phrases before the last don't get it, since only
	// one phrase ended the dictation.
	MisheardEnding bool
}

// What matched a removed phrase's first word, as Result.By names it.
const (
	ByTrigger        = "trigger"
	ByAlias          = "alias"
	ByNearMiss       = "near-miss"
	ByMisheardEnding = "misheard-ending"
)

// tailWords is how many words Result.Tail holds: enough to show a phrase and
// what came before it, which decides whether it stands apart, and a trigger
// word transcribed as two words (ADR-0033).
const tailWords = 3

// Result is what Apply did to a text.
type Result struct {
	// Text is the text with its trailing phrases removed.
	Text string

	// Removed is what was removed, exactly as it was transcribed, or "".
	Removed string

	// By says what matched each removed phrase's first word, in the order
	// the phrases appear: ByTrigger, ByAlias, ByNearMiss or ByMisheardEnding.
	By []string

	// Tail is the text's last three words before trimming, with the
	// punctuation and spaces in and after them as transcribed.
	Tail string
}

// Trim removes trailing phrases from the end of text, repeating while the end
// is still one, and keeps the punctuation that ended the sentence.
func (r Rule) Trim(text string) string {
	return r.Apply(text).Text
}

// Apply is Trim, also saying what it removed and why.
func (r Rule) Apply(text string) Result {
	newline := ""
	if strings.HasSuffix(text, "\n") {
		newline = "\n"
	}
	orig := []rune(strings.TrimRightFunc(text, unicode.IsSpace))
	res := Result{Tail: tail(orig, tailWords)}
	out, cut := orig, len(orig)
	misheardEnding := r.MisheardEnding
	for {
		next, start, by, ok := r.trimOnce(out, misheardEnding)
		if !ok {
			break
		}
		// Each phrase removed lies before the last, in the text as transcribed.
		out, cut = next, start
		res.By = append([]string{by}, res.By...)
		misheardEnding = false // only the last phrase ended the dictation
	}
	res.Removed = string(orig[cut:])
	if len(out) > 0 {
		res.Text = string(out) + newline
	}
	return res
}

// tail is the last n words of text, with the punctuation and spaces in and
// after them.
func tail(text []rune, n int) string {
	start, end := len(text), len(text)
	for range n {
		s, _ := lastWord(text, end)
		if s < 0 {
			break
		}
		start, end = s, s
	}
	return string(text[start:])
}

// trimOnce removes one trailing phrase, if the end is one.
// It returns what's left, where the phrase started, and what matched its
// first word.
func (r Rule) trimOnce(text []rune, misheardEnding bool) ([]rune, int, string, bool) {
	// Set aside the punctuation and spaces at the end, keeping the marks that
	// end a sentence, such as "?", "??" or "...", in order.
	end := len(text)
	var marks []rune
	for end > 0 && (isPunct(text[end-1]) || unicode.IsSpace(text[end-1])) {
		if strings.ContainsRune(terminal, text[end-1]) {
			marks = append([]rune{text[end-1]}, marks...)
		}
		end--
	}

	lastStart, lastEnd := lastWord(text, end)
	if lastStart < 0 || !isEndWord(string(text[lastStart:lastEnd]), r.EndWords) {
		return nil, 0, "", false
	}
	firstStart, firstEnd := lastWord(text, lastStart)
	if firstStart < 0 {
		return nil, 0, "", false
	}
	by, ok := r.match(string(text[firstStart:firstEnd]))
	if !ok {
		if !misheardEnding || !standsApart(text[:firstStart]) {
			return nil, 0, "", false
		}
		by = ByMisheardEnding
	}

	rest := text[:firstStart]
	for len(rest) > 0 && (unicode.IsSpace(rest[len(rest)-1]) || strings.ContainsRune(dangling, rest[len(rest)-1])) {
		rest = rest[:len(rest)-1]
	}
	if len(rest) > 0 && len(marks) > 0 && !endsSentence(rest) {
		rest = append(rest[:len(rest):len(rest)], marks...)
	}
	return rest, firstStart, by, true
}

// standsApart reports whether a phrase following before stands apart from
// the sentence: before is empty, or ends a sentence, or ends with a comma,
// semicolon, colon or dash.
func standsApart(before []rune) bool {
	i := len(before)
	for i > 0 && unicode.IsSpace(before[i-1]) {
		i--
	}
	if i == 0 {
		return true
	}
	return endsSentence(before[:i]) || strings.ContainsRune(dangling, before[i-1])
}

// endsSentence reports whether text already ends a sentence, looking past
// closing quotes and brackets.
func endsSentence(text []rune) bool {
	i := len(text)
	for i > 0 && strings.ContainsRune(closers, text[i-1]) {
		i--
	}
	return i > 0 && strings.ContainsRune(terminal, text[i-1])
}

// lastWord finds the last word ending at or before end, skipping anything
// that isn't part of a word, and returns its bounds, or -1 if there is none.
func lastWord(text []rune, end int) (int, int) {
	for end > 0 && !isWordRune(text[end-1]) {
		end--
	}
	if end == 0 {
		return -1, -1
	}
	start := end
	for start > 0 && isWordRune(text[start-1]) {
		start--
	}
	return start, end
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || r == '’'
}

func isPunct(r rune) bool { return unicode.IsPunct(r) && r != '\'' && r != '’' }

func isEndWord(w string, endWords []string) bool {
	for _, e := range endWords {
		if strings.EqualFold(w, e) {
			return true
		}
	}
	return false
}

// match reports whether w is the trigger word, one of its aliases, or, with
// NearMisses, a near-miss of either, and which.
func (r Rule) match(w string) (string, bool) {
	for i, t := range r.Triggers {
		if strings.EqualFold(w, t) {
			return map[bool]string{true: ByTrigger, false: ByAlias}[i == 0], true
		}
	}
	if r.NearMisses {
		for _, t := range r.Triggers {
			if nearTrigger(w, t) {
				return ByNearMiss, true
			}
		}
	}
	return "", false
}

// nearTrigger reports whether w is the trigger word or a near-miss of it: no
// shorter than it, and one letter different for a word of up to five letters,
// two for a longer one, so a short trigger word doesn't match unrelated short
// words such as "ox" for "vox".
func nearTrigger(w, trigger string) bool {
	w, trigger = strings.ToLower(w), strings.ToLower(trigger)
	if len([]rune(w)) < len([]rune(trigger)) {
		return false
	}
	allowed := 1
	if len([]rune(trigger)) > 5 {
		allowed = 2
	}
	return distance(w, trigger) <= allowed
}

// distance is the Levenshtein distance between a and b: the fewest single
// letters inserted, removed or changed to turn one into the other.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
