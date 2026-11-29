// Package game holds the rules of play: what clients may see, how answers are checked,
// and how submitted results are validated and scored.
package game

import (
	"hash/fnv"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/harshit3011/logicle/internal/content"
)

// MaxAnswerLen bounds a submitted quiz answer.
const MaxAnswerLen = 200

// Normalize folds a short answer for comparison: case-insensitive, all whitespace removed,
// surrounding quotes/backticks and a trailing period dropped. So "  Priority Inversion. "
// matches "priority inversion", and "O(n ^ 2)" matches "O(n^2)".
func Normalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.Trim(s, "\"'`")
	s = strings.TrimSuffix(s, ".")
	return strings.Join(strings.Fields(s), "")
}

// CheckAnswer reports whether given answers q. MCQ answers must be the exact option text
// (clients send back the option they tapped); short answers are normalized and compared
// against the answer and every accepted alternative.
func CheckAnswer(q content.Question, given string) bool {
	given = strings.TrimSpace(given)
	if given == "" || len(given) > MaxAnswerLen {
		return false
	}
	switch q.Kind {
	case content.KindMCQ:
		return given == q.Answer
	case content.KindShort:
		n := Normalize(given)
		if n == "" {
			return false
		}
		for _, a := range append([]string{q.Answer}, q.Accept...) {
			if Normalize(a) == n {
				return true
			}
		}
	}
	return false
}

// ShuffledOptions returns the options of question index qi in a deterministic order derived from
// the challenge ID, so authors can list the right answer first without giving it away, and every
// client (and CDN cache) sees the same order.
func ShuffledOptions(challengeID string, qi int, options []string) []string {
	out := slices.Clone(options)
	h := fnv.New64a()
	h.Write([]byte(challengeID))
	h.Write([]byte{byte(qi)})
	seed := h.Sum64()
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}
