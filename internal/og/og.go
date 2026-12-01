// Package og renders the 1200×630 social preview image for the daily challenge.
//
// It draws with the brand fonts (Inter, JetBrains Mono — SIL OFL) and Twemoji topic icons
// (CC-BY 4.0), all embedded, so the binary needs no system fonts or network at runtime.
// The card shows only what the daily page itself shows before playing: no answers.
package og

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed assets
var assets embed.FS

const (
	W, H = 1200, 630
	pad  = 72
)

// Palette mirrors the web theme tokens (dark).
var (
	canvas    = hex("#0d1117")
	border    = hex("#30363d")
	text      = hex("#e6edf3")
	muted     = hex("#7d8590")
	success   = hex("#3fb950")
	attention = hex("#d29922")
	surface2  = hex("#21262d")
)

// Card is the content of a daily preview.
type Card struct {
	Brand  string
	Site   string // host shown in the footer, e.g. logicle.example.com
	Number int
	Date   time.Time
	Title  string
	Topic  Topic
	Format string // design | quiz
	Level  string
}

// Topic is the label drawn on the card.
type Topic struct {
	Name  string
	Emoji string
	Color string // #rrggbb
}

// Renderer holds parsed fonts and icons; safe for concurrent use.
type Renderer struct {
	regular, bold, mono *opentype.Font
	faces               sync.Map // faceKey → font.Face (faces aren't safe for concurrent use, so guarded)
	mu                  sync.Mutex
	emoji               map[string]image.Image
}

type faceKey struct {
	f    *opentype.Font
	size float64
}

// New parses the embedded assets.
func New() (*Renderer, error) {
	r := &Renderer{emoji: map[string]image.Image{}}
	var err error
	if r.regular, err = loadFont("assets/Inter-Regular.ttf"); err != nil {
		return nil, err
	}
	if r.bold, err = loadFont("assets/Inter-Bold.ttf"); err != nil {
		return nil, err
	}
	if r.mono, err = loadFont("assets/JetBrainsMono-Medium.ttf"); err != nil {
		return nil, err
	}
	entries, err := assets.ReadDir("assets/emoji")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		b, err := assets.ReadFile("assets/emoji/" + e.Name())
		if err != nil {
			return nil, err
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("og: emoji %s: %w", e.Name(), err)
		}
		r.emoji[strings.TrimSuffix(e.Name(), ".png")] = img
	}
	return r, nil
}

func loadFont(path string) (*opentype.Font, error) {
	b, err := assets.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := opentype.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("og: %s: %w", path, err)
	}
	return f, nil
}

// Daily renders the preview for one daily challenge as PNG bytes.
func (r *Renderer) Daily(c Card) ([]byte, error) {
	r.mu.Lock() // font faces carry glyph caches that aren't goroutine-safe
	defer r.mu.Unlock()
	img := r.frame(c.Brand, fmt.Sprintf("#%d · %s", c.Number, c.Date.Format("Mon, Jan 2")))

	// Labels row: topic chip, then format + level outline pills.
	y := 196
	x := pad
	x = r.topicChip(img, x, y, c.Topic) + 14
	x = r.pill(img, x, y, c.Format) + 12
	r.pill(img, x, y, c.Level)

	// Title: up to three lines, ellipsized.
	// Big for short titles; a smaller size buys a third line for long ones.
	size := 68.0
	titleFace := r.face(r.bold, size)
	lines := wrap(titleFace, c.Title, W-2*pad, 2)
	if measure(titleFace, strings.Join(lines, " ")) < measure(titleFace, c.Title) || strings.HasSuffix(lines[len(lines)-1], "…") {
		size = 56
		titleFace = r.face(r.bold, size)
		lines = wrap(titleFace, c.Title, W-2*pad, 3)
	}
	ty := 322
	for _, l := range lines {
		drawText(img, titleFace, pad, ty, l, text)
		ty += int(size * 1.2)
	}

	r.footer(img, c.Site, "New challenge daily at 00:00 UTC")
	return encode(img)
}

// PreLaunch renders the teaser shown before challenge #1.
func (r *Renderer) PreLaunch(brand, site string, launch time.Time) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	img := r.frame(brand, "coming soon")
	drawText(img, r.face(r.bold, 72), pad, 300, brand+" #1 drops "+launch.Format("Jan 2"), text)
	drawText(img, r.face(r.regular, 36), pad, 370, "A daily interview-prep challenge for developers.", muted)
	r.footer(img, site, "One challenge a day · same for everyone")
	return encode(img)
}

// frame draws the background, top strip, logo and brand, and a right-aligned header note.
func (r *Renderer) frame(brand, note string) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	draw.Draw(img, img.Bounds(), &image.Uniform{canvas}, image.Point{}, draw.Src)
	fillRect(img, image.Rect(0, 0, W, 8), success)

	// Logo: 2×2 squares like the app header.
	s, g := 20, 5
	ly := 72
	roundRect(img, rectF(pad, ly, s, s), 4, success)
	roundRect(img, rectF(pad+s+g, ly, s, s), 4, success)
	roundRect(img, rectF(pad, ly+s+g, s, s), 4, attention)
	roundRect(img, rectF(pad+s+g, ly+s+g, s, s), 4, border)
	drawText(img, r.face(r.bold, 38), pad+2*s+g+18, ly+s+g+14, brand, text)

	mono := r.face(r.mono, 30)
	drawText(img, mono, W-pad-measure(mono, note), ly+s+g+12, note, muted)
	fillRect(img, image.Rect(pad, 152, W-pad, 154), border)
	return img
}

func (r *Renderer) footer(img *image.RGBA, site, tagline string) {
	y := H - pad - 36
	cols := []color.RGBA{success, success, surface2, success, attention}
	for i, c := range cols {
		roundRect(img, rectF(pad+i*44, y, 36, 36), 6, c)
	}
	mono := r.face(r.mono, 26)
	siteX := W - pad - measure(mono, site)
	drawText(img, mono, siteX, y+27, site, muted)
	tagFace, tagX := r.face(r.regular, 26), pad+5*44+16
	if tagX+measure(tagFace, tagline)+32 <= siteX { // drop the tagline rather than collide with a long host
		drawText(img, tagFace, tagX, y+27, tagline, muted)
	}
}

// topicChip draws an issue-label pill in the topic colour and returns its right edge.
func (r *Renderer) topicChip(img *image.RGBA, x, y int, t Topic) int {
	c := hex(t.Color)
	f := r.face(r.bold, 30)
	const h, icon = 56, 34
	w := 22 + icon + 12 + measure(f, t.Name) + 24
	bg := mix(c, canvas, 0.18)
	roundRect(img, rectF(x, y, w, h), h/2, mix(c, canvas, 0.45))
	roundRect(img, rectF(x+2, y+2, w-4, h-4), h/2-2, bg)
	if e := r.emoji[emojiKey(t.Emoji)]; e != nil {
		dst := image.Rect(x+22, y+(h-icon)/2, x+22+icon, y+(h-icon)/2+icon)
		draw.CatmullRom.Scale(img, dst, e, e.Bounds(), draw.Over, nil)
	}
	drawText(img, f, x+22+icon+12, y+38, t.Name, mix(c, color.RGBA{255, 255, 255, 255}, 0.62))
	return x + w
}

// pill draws a neutral outline label and returns its right edge.
func (r *Renderer) pill(img *image.RGBA, x, y int, label string) int {
	f := r.face(r.regular, 28)
	const h = 56
	w := measure(f, label) + 44
	roundRect(img, rectF(x, y, w, h), h/2, border)
	roundRect(img, rectF(x+2, y+2, w-4, h-4), h/2-2, canvas)
	drawText(img, f, x+22, y+38, label, muted)
	return x + w
}

func (r *Renderer) face(f *opentype.Font, size float64) font.Face {
	k := faceKey{f, size}
	if v, ok := r.faces.Load(k); ok {
		return v.(font.Face)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		panic(err) // only fails for invalid options, which are constants here
	}
	r.faces.Store(k, face)
	return face
}

// emojiKey maps an emoji to its Twemoji file name: lowercase hex code points joined by "-",
// dropping U+FE0F unless the sequence contains a zero-width joiner.
func emojiKey(e string) string {
	zwj := strings.ContainsRune(e, 0x200d)
	var parts []string
	for _, r := range e {
		if r == 0xfe0f && !zwj {
			continue
		}
		parts = append(parts, fmt.Sprintf("%x", r))
	}
	return strings.Join(parts, "-")
}

// wrap greedily breaks s into at most maxLines lines of width ≤ maxW, ellipsizing the last.
func wrap(f font.Face, s string, maxW, maxLines int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for i, w := range words {
		try := strings.TrimSpace(cur + " " + w)
		if cur == "" || measure(f, try) <= maxW {
			cur = try
			continue
		}
		lines = append(lines, cur)
		cur = w
		if len(lines) == maxLines-1 {
			cur = strings.Join(words[i:], " ")
			break
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	if last := len(lines) - 1; last >= 0 && measure(f, lines[last]) > maxW {
		l := []rune(lines[last])
		for len(l) > 0 && measure(f, strings.TrimSpace(string(l))+"…") > maxW {
			l = l[:len(l)-1]
		}
		cut := strings.TrimSpace(string(l))
		if i := strings.LastIndexByte(cut, ' '); i > len(cut)/2 { // prefer a word boundary
			cut = strings.TrimRight(cut[:i], " ,;:·-")
		}
		lines[last] = cut + "…"
	}
	return lines
}

func measure(f font.Face, s string) int { return font.MeasureString(f, s).Ceil() }

func drawText(img *image.RGBA, f font.Face, x, baseline int, s string, c color.RGBA) {
	d := font.Drawer{Dst: img, Src: &image.Uniform{c}, Face: f, Dot: fixed.P(x, baseline)}
	d.DrawString(s)
}

func fillRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Over)
}

type rectf struct{ x, y, w, h float64 }

func rectF(x, y, w, h int) rectf { return rectf{float64(x), float64(y), float64(w), float64(h)} }

// roundRect fills an anti-aliased rounded rectangle using a signed-distance coverage mask.
func roundRect(img *image.RGBA, r rectf, radius int, c color.RGBA) {
	rad := math.Min(float64(radius), math.Min(r.w, r.h)/2)
	bounds := image.Rect(int(r.x), int(r.y), int(math.Ceil(r.x+r.w)), int(math.Ceil(r.y+r.h)))
	mask := image.NewAlpha(bounds)
	cx, cy := r.x+r.w/2, r.y+r.h/2
	hx, hy := r.w/2-rad, r.h/2-rad
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			dx := math.Max(math.Abs(float64(px)+0.5-cx)-hx, 0)
			dy := math.Max(math.Abs(float64(py)+0.5-cy)-hy, 0)
			d := math.Hypot(dx, dy) - rad
			a := math.Max(0, math.Min(1, 0.5-d))
			mask.SetAlpha(px, py, color.Alpha{uint8(a * 255)})
		}
	}
	draw.DrawMask(img, bounds, &image.Uniform{c}, image.Point{}, mask, bounds.Min, draw.Over)
}

// mix returns a*p + b*(1-p), like CSS color-mix(in srgb, a p%, b).
func mix(a, b color.RGBA, p float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*p + float64(y)*(1-p))) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

// hex parses #rrggbb; anything else falls back to the muted grey.
func hex(s string) color.RGBA {
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b); err != nil || len(s) != 7 {
		return color.RGBA{0x7d, 0x85, 0x90, 255}
	}
	return color.RGBA{r, g, b, 255}
}

func encode(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
