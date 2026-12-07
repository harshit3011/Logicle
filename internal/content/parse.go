package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// frontmatter is the YAML header of a challenge file. Unknown keys are rejected so typos
// like `keypoints:` fail loudly instead of silently producing an empty field.
type frontmatter struct {
	ID               string     `yaml:"id"`
	Slug             string     `yaml:"slug"`
	Title            string     `yaml:"title"`
	Topic            string     `yaml:"topic"`
	Format           string     `yaml:"format"`
	Level            string     `yaml:"level"`
	Tags             []string   `yaml:"tags"`
	EstimatedMinutes int        `yaml:"estimated_minutes"`
	PracticeOnly     bool       `yaml:"practice_only"`
	Hints            []string   `yaml:"hints"`
	KeyPoints        []string   `yaml:"key_points"`
	Questions        []Question `yaml:"questions"`
}

var referenceHeading = regexp.MustCompile(`(?im)^##[ \t]+reference answer[ \t]*$`)

// normalize strips a BOM and converts CRLF so files edited on Windows hash and parse identically.
func normalize(src []byte) string {
	s := strings.TrimPrefix(string(src), string(rune(0xFEFF)))
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// splitFrontmatter returns the YAML header and markdown body of a normalized file.
func splitFrontmatter(s string) (fm, body string, err error) {
	lines := strings.Split(s, "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], " \t") != "---" {
		return "", "", errors.New("file must start with a '---' frontmatter line")
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], " \t") == "---" {
			return strings.Join(lines[1:i], "\n"), strings.Join(lines[i+1:], "\n"), nil
		}
	}
	return "", "", errors.New("frontmatter is not closed with a '---' line")
}

func decodeFrontmatter(fm string) (frontmatter, error) {
	var out frontmatter
	dec := yaml.NewDecoder(bytes.NewBufferString(fm))
	dec.KnownFields(true)
	if err := dec.Decode(&out); err != nil {
		return out, err
	}
	return out, nil
}

// splitReference splits a design body into prompt and reference answer.
// It returns the number of reference headings found so the validator can complain precisely.
func splitReference(body string) (prompt, reference string, headings int) {
	locs := referenceHeading.FindAllStringIndex(body, -1)
	if len(locs) != 1 {
		return strings.TrimSpace(body), "", len(locs)
	}
	return strings.TrimSpace(body[:locs[0][0]]), strings.TrimSpace(body[locs[0][1]:]), 1
}
