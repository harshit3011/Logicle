package og

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestEmojiKey(t *testing.T) {
	cases := map[string]string{"🗄️": "1f5c4", "☁️": "2601", "🧩": "1f9e9", "👩‍💻": "1f469-200d-1f4bb"}
	for in, want := range cases {
		if got := emojiKey(in); got != want {
			t.Errorf("emojiKey(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every configured topic needs a bundled icon, or its card silently loses the emoji.
func TestEveryTopicHasAnIcon(t *testing.T) {
	r := mustNew(t)
	b, err := os.ReadFile("../../config/topics.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`emoji:\s*"([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
		if r.emoji[emojiKey(m[1])] == nil {
			t.Errorf("no assets/emoji/%s.png for topic emoji %s (download it from Twemoji 72x72)", emojiKey(m[1]), m[1])
		}
	}
}

func TestRenders(t *testing.T) {
	r := mustNew(t)
	card := Card{
		Brand: "Logicle", Site: "logicle.example.com", Number: 42, Date: time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC),
		Title: "Design a URL shortener that survives a celebrity tweet storm and a regional outage at the same time, without losing a single click",
		Topic: Topic{Name: "System Design", Emoji: "🏗️", Color: "#0969da"}, Format: "design", Level: "senior",
	}
	daily, err := r.Daily(card)
	if err != nil {
		t.Fatal(err)
	}
	pre, err := r.PreLaunch("Logicle", "logicle.example.com", time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range map[string][]byte{"daily": daily, "prelaunch": pre} {
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := img.Bounds().Size(); got.X != W || got.Y != H {
			t.Errorf("%s: size %v, want %dx%d", name, got, W, H)
		}
		// OG_OUT=dir writes the images for eyeballing.
		if dir := os.Getenv("OG_OUT"); dir != "" {
			_ = os.WriteFile(filepath.Join(dir, name+".png"), b, 0o644)
		}
	}
}

func TestWrapEllipsizes(t *testing.T) {
	r := mustNew(t)
	f := r.face(r.bold, 66)
	lines := wrap(f, strings.Repeat("word ", 200), 600, 3)
	if len(lines) != 3 || !strings.HasSuffix(lines[2], "…") {
		t.Fatalf("want 3 lines ending in an ellipsis, got %q", lines)
	}
	for _, l := range lines {
		if measure(f, l) > 600 {
			t.Errorf("line too wide: %q", l)
		}
	}
	if got := wrap(f, "Short title", 600, 3); len(got) != 1 || got[0] != "Short title" {
		t.Errorf("short title: %q", got)
	}
}

func mustNew(t *testing.T) *Renderer {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return r
}
