package locker

import (
	"image"
	"image/color"
	"image/draw"
	"os"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type Renderer struct {
	bodyFace font.Face
}

func NewRenderer() *Renderer {
	r := &Renderer{
		bodyFace: basicfont.Face7x13,
	}
	fontBytes := findSystemFont()
	if fontBytes == nil {
		return r
	}
	// 小さめで落ち着いたサイズ (18px)
	if f, err := loadFontFace(fontBytes, 18); err == nil {
		r.bodyFace = f
	}
	return r
}

func findSystemFont() []byte {
	candidates := []string{
		"/usr/share/fonts/noto-cjk/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/google-noto-cjk/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/OTF/NotoSansCJKjp-Regular.otf",
		"/usr/share/fonts/TTF/DejaVuSans.ttf",
	}
	out, err := exec.Command("fc-match", "-f", "%{file}", "sans-serif:lang=ja").Output()
	if err == nil {
		p := strings.TrimSpace(string(out))
		if p != "" {
			candidates = append([]string{p}, candidates...)
		}
	}
	for _, p := range candidates {
		if b, err := os.ReadFile(p); err == nil {
			return b
		}
	}
	return nil
}

func loadFontFace(data []byte, size float64) (font.Face, error) {
	var fnt *opentype.Font
	var err error
	if col, errCol := opentype.ParseCollection(data); errCol == nil {
		fnt, err = col.Font(0)
	} else {
		fnt, err = opentype.Parse(data)
	}
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(fnt, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
}

func (r *Renderer) RenderBGRA(w, h int, title, message string, total, remaining time.Duration) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// 完全な黒背景
	bg := color.RGBA{0, 0, 0, 255}
	draw.Draw(img, img.Bounds(), &image.Uniform{bg}, image.Point{}, draw.Src)

	// 落ち着いたグレー文字
	textCol := color.RGBA{145, 145, 150, 255}

	lines := wrapText(message, 40)
	lineHeight := 28
	totalH := len(lines) * lineHeight
	startY := (h-totalH)/2 + 16

	for i, line := range lines {
		drawCentered(img, r.bodyFace, w, startY+(i*lineHeight), line, textCol)
	}

	pix := img.Pix
	bgra := make([]byte, len(pix))
	for i := 0; i < len(pix); i += 4 {
		bgra[i] = pix[i+2]
		bgra[i+1] = pix[i+1]
		bgra[i+2] = pix[i]
		bgra[i+3] = 255
	}
	return bgra
}

func drawCentered(img *image.RGBA, face font.Face, w, y int, text string, col color.Color) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
	}
	adv := d.MeasureString(text).Ceil()
	x := (w - adv) / 2
	if x < 10 {
		x = 10
	}
	d.Dot = fixed.P(x, y)
	d.DrawString(text)
}

func wrapText(s string, maxRunes int) []string {
	runes := []rune(s)
	var lines []string
	for len(runes) > maxRunes {
		lines = append(lines, string(runes[:maxRunes]))
		runes = runes[maxRunes:]
	}
	if len(runes) > 0 {
		lines = append(lines, string(runes))
	}
	return lines
}
