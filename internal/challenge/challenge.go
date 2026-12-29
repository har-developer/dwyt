package challenge

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"dwyt/internal/i18n"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func VerifyWithBrowser(codeLen int, prompt string, dict i18n.Dict) (bool, int) {
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	theme := huh.ThemeBase()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Printf("server error: %v\n", err)
		return false, 0
	}
	defer ln.Close()

	var mu sync.RWMutex
	code := randomCode(codeLen)
	pngBytes := renderChallengePNG(code)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, challengeHTML)
	})
	mux.HandleFunc("/challenge.png", func(w http.ResponseWriter, r *http.Request) {
		mu.RLock()
		data := pngBytes
		mu.RUnlock()
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		_, _ = w.Write(data)
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	_ = exec.Command("xdg-open", url).Start()

	fmt.Println("\n" + dim.Render(dict.BrowserOpened+url))
	fmt.Println(dim.Render(prompt))

	retries := 0
	for {
		var typed string
		startAt := time.Now()
		// Title("") にして Prompt("> ") のみ指定することで > が1個だけ表示される
		err := huh.NewInput().Prompt("> ").Value(&typed).WithTheme(theme).Run()
		elapsed := time.Since(startAt)

		if err != nil {
			return false, retries
		}

		if elapsed < time.Duration(codeLen)*60*time.Millisecond {
			retries++
			mu.Lock()
			code = randomCode(codeLen)
			pngBytes = renderChallengePNG(code)
			mu.Unlock()
			fmt.Println(dim.Render(dict.InvalidSpeedReset))
			continue
		}

		mu.RLock()
		expected := code
		mu.RUnlock()

		if strings.TrimSpace(typed) != expected {
			retries++
			fmt.Println(dim.Render(dict.ChallengeMismatch))
			continue
		}
		return true, retries
	}
}

func randomCode(length int) string {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	var sb strings.Builder
	for i := 0; i < length; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		sb.WriteByte(chars[n.Int64()])
	}
	return sb.String()
}

func renderChallengePNG(code string) []byte {
	face := loadMonoFace(20)

	dMeasure := &font.Drawer{Face: face}
	textW := dMeasure.MeasureString(code).Ceil()
	metrics := face.Metrics()

	w := textW + 40
	h := 56

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{255, 255, 255, 255}}, image.Point{}, draw.Src)

	x := (w - textW) / 2
	y := (h + metrics.Ascent.Ceil() - metrics.Descent.Ceil()) / 2

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.RGBA{0, 0, 0, 255}),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(code)

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func loadMonoFace(size float64) font.Face {
	candidates := []string{
		"/usr/share/fonts/TTF/DejaVuSansMono.ttf",
		"/usr/share/fonts/liberation/LiberationMono-Regular.ttf",
		"/usr/share/fonts/noto/NotoSansMono-Regular.ttf",
	}
	if out, err := exec.Command("fc-match", "-f", "%{file}", "monospace").Output(); err == nil {
		if p := strings.TrimSpace(string(out)); p != "" {
			candidates = append([]string{p}, candidates...)
		}
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var fnt *opentype.Font
		if col, errCol := opentype.ParseCollection(data); errCol == nil {
			fnt, err = col.Font(0)
		} else {
			fnt, err = opentype.Parse(data)
		}
		if err == nil {
			if face, errF := opentype.NewFace(fnt, &opentype.FaceOptions{
				Size:    size,
				DPI:     72,
				Hinting: font.HintingFull,
			}); errF == nil {
				return face
			}
		}
	}
	return basicfont.Face7x13
}

const challengeHTML = `<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>dwyt</title>
<style>
  html, body {
    margin: 0; padding: 16px;
    background: #ffffff;
    user-select: none; -webkit-user-select: none;
  }
  img {
    max-width: 96vw;
    height: auto;
    pointer-events: none;
    user-select: none; -webkit-user-select: none;
    -webkit-user-drag: none;
  }
</style>
</head>
<body oncontextmenu="return false;" ondragstart="return false;" onselectstart="return false;">
  <img src="/challenge.png" alt="" draggable="false">
  <script>
    document.addEventListener('keydown', function(e) {
      if ((e.ctrlKey || e.metaKey) && ['c','s','u','p','a'].includes(e.key.toLowerCase())) {
        e.preventDefault();
      }
    });
  </script>
</body>
</html>`
