package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var (
	idPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

const (
	designHints      = 3
	minKeyPoints     = 5
	maxKeyPoints     = 6
	maxKeyPointRunes = 160 // key points are short, checkable statements
	quizQuestions    = 5
	minOptions       = 2
	maxOptions       = 6
	maxMinutes       = 120
)

// parseChallenge parses and validates a single file. dir is the topic directory it lives in.
func parseChallenge(path, dir string, src []byte, topics map[string]bool) (Challenge, Errors) {
	var errs Errors
	s := normalize(src)
	fmText, body, err := splitFrontmatter(s)
	if err != nil {
		errs.add(path, "", "%v", err)
		return Challenge{}, errs
	}
	fm, err := decodeFrontmatter(fmText)
	if err != nil {
		errs.add(path, "frontmatter", "invalid YAML: %v", err)
		return Challenge{}, errs
	}

	c := Challenge{
		ID: fm.ID, Slug: fm.Slug, Title: strings.TrimSpace(fm.Title), Topic: fm.Topic,
		Format: fm.Format, Level: fm.Level, Tags: fm.Tags, EstimatedMinutes: fm.EstimatedMinutes,
		PracticeOnly: fm.PracticeOnly,
		SourcePath:   path, ContentHash: hashOf(s),
	}
	if c.Tags == nil {
		c.Tags = []string{}
	}

	if !idPattern.MatchString(fm.ID) {
		errs.add(path, "id", "required; lowercase letters, digits and dashes (got %q)", fm.ID)
	}
	if !idPattern.MatchString(fm.Slug) {
		errs.add(path, "slug", "required; lowercase letters, digits and dashes (got %q)", fm.Slug)
	}
	if c.Title == "" {
		errs.add(path, "title", "required")
	}
	switch {
	case fm.Topic == "":
		errs.add(path, "topic", "required")
	case !topics[fm.Topic]:
		errs.add(path, "topic", "unknown topic %q (see config/topics.yaml)", fm.Topic)
	case fm.Topic != dir:
		errs.add(path, "topic", "%q does not match its directory content/%s/", fm.Topic, dir)
	}
	if !slices.Contains(Formats, fm.Format) {
		errs.add(path, "format", "must be one of %v (got %q)", Formats, fm.Format)
	}
	if !slices.Contains(Levels, fm.Level) {
		errs.add(path, "level", "must be one of %v (got %q)", Levels, fm.Level)
	}
	for i, tag := range fm.Tags {
		if !idPattern.MatchString(tag) {
			errs.add(path, fmt.Sprintf("tags[%d]", i), "lowercase letters, digits and dashes (got %q)", tag)
		}
	}
	if fm.EstimatedMinutes < 1 || fm.EstimatedMinutes > maxMinutes {
		errs.add(path, "estimated_minutes", "must be between 1 and %d (got %d)", maxMinutes, fm.EstimatedMinutes)
	}

	switch fm.Format {
	case FormatDesign:
		validateDesign(path, fm, body, &c, &errs)
	case FormatQuiz:
		validateQuiz(path, fm, body, &c, &errs)
	}
	return c, errs
}

func validateDesign(path string, fm frontmatter, body string, c *Challenge, errs *Errors) {
	if len(fm.Questions) > 0 {
		errs.add(path, "questions", "not allowed for format design")
	}
	if len(fm.Hints) != designHints {
		errs.add(path, "hints", "design challenges need exactly %d hints (got %d)", designHints, len(fm.Hints))
	}
	for i, h := range fm.Hints {
		if strings.TrimSpace(h) == "" {
			errs.add(path, fmt.Sprintf("hints[%d]", i), "must not be empty")
		}
	}
	if n := len(fm.KeyPoints); n < minKeyPoints || n > maxKeyPoints {
		errs.add(path, "key_points", "need %d-%d key points (got %d)", minKeyPoints, maxKeyPoints, n)
	}
	for i, kp := range fm.KeyPoints {
		field := fmt.Sprintf("key_points[%d]", i)
		switch n := utf8.RuneCountInString(kp); {
		case strings.TrimSpace(kp) == "":
			errs.add(path, field, "must not be empty")
		case n > maxKeyPointRunes:
			errs.add(path, field, "keep key points short and checkable (max %d chars, got %d)", maxKeyPointRunes, n)
		}
	}
	prompt, ref, headings := splitReference(body)
	switch {
	case headings == 0:
		errs.add(path, "body", `missing a "## Reference answer" section`)
	case headings > 1:
		errs.add(path, "body", `has %d "## Reference answer" headings; expected exactly 1`, headings)
	default:
		if prompt == "" {
			errs.add(path, "body", "prompt (text before the reference answer) must not be empty")
		}
		if ref == "" {
			errs.add(path, "body", "reference answer section must not be empty")
		}
	}
	c.PromptMD, c.ReferenceMD = prompt, ref
	c.Hints, c.KeyPoints, c.Questions = trimAll(fm.Hints), trimAll(fm.KeyPoints), []Question{}
}

func validateQuiz(path string, fm frontmatter, body string, c *Challenge, errs *Errors) {
	if len(fm.Hints) > 0 {
		errs.add(path, "hints", "not allowed for format quiz")
	}
	if len(fm.KeyPoints) > 0 {
		errs.add(path, "key_points", "not allowed for format quiz")
	}
	if _, _, headings := splitReference(body); headings > 0 {
		errs.add(path, "body", `"## Reference answer" is only for design challenges`)
	}
	if len(fm.Questions) != quizQuestions {
		errs.add(path, "questions", "quizzes need exactly %d questions (got %d)", quizQuestions, len(fm.Questions))
	}
	qs := make([]Question, len(fm.Questions))
	for i, q := range fm.Questions {
		f := func(name string) string { return fmt.Sprintf("questions[%d].%s", i, name) }
		q.Prompt = strings.TrimSpace(q.Prompt)
		q.Answer = strings.TrimSpace(q.Answer)
		q.Explanation = strings.TrimSpace(q.Explanation)
		if q.Prompt == "" {
			errs.add(path, f("prompt"), "required")
		}
		if q.Explanation == "" {
			errs.add(path, f("explanation"), "required")
		}
		if q.Answer == "" {
			errs.add(path, f("answer"), "required")
		}
		switch q.Kind {
		case KindMCQ:
			if n := len(q.Options); n < minOptions || n > maxOptions {
				errs.add(path, f("options"), "mcq needs %d-%d options (got %d)", minOptions, maxOptions, n)
			}
			seen := map[string]bool{}
			for j, o := range q.Options {
				o = strings.TrimSpace(o)
				q.Options[j] = o
				field := fmt.Sprintf("questions[%d].options[%d]", i, j)
				switch {
				case o == "":
					errs.add(path, field, "must not be empty")
				case seen[o]:
					errs.add(path, field, "duplicate option %q", o)
				}
				seen[o] = true
			}
			if q.Answer != "" && !seen[q.Answer] {
				errs.add(path, f("answer"), "must exactly match one of the options (got %q)", q.Answer)
			}
			if len(q.Accept) > 0 {
				errs.add(path, f("accept"), "only allowed for kind short")
			}
		case KindShort:
			if len(q.Options) > 0 {
				errs.add(path, f("options"), "not allowed for kind short")
			}
			for j, a := range q.Accept {
				if strings.TrimSpace(a) == "" {
					errs.add(path, fmt.Sprintf("questions[%d].accept[%d]", i, j), "must not be empty")
				}
			}
			q.Accept = trimAll(q.Accept)
		default:
			errs.add(path, f("kind"), "must be %q or %q (got %q)", KindMCQ, KindShort, q.Kind)
		}
		if q.Options == nil {
			q.Options = []string{}
		}
		if q.Accept == nil {
			q.Accept = []string{}
		}
		qs[i] = q
	}
	c.PromptMD, c.ReferenceMD = strings.TrimSpace(body), ""
	c.Hints, c.KeyPoints, c.Questions = []string{}, []string{}, qs
}

func trimAll(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, strings.TrimSpace(s))
	}
	return out
}
