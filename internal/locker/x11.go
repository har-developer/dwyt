package locker

import (
	"fmt"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

func LockX11(until time.Time, total time.Duration, title, message string) error {
	conn, err := xgb.NewConn()
	if err != nil {
		return fmt.Errorf("x11 connect failed: %w", err)
	}
	defer conn.Close()

	screen := xproto.Setup(conn).DefaultScreen(conn)
	w := int(screen.WidthInPixels)
	h := int(screen.HeightInPixels)

	win, err := xproto.NewWindowId(conn)
	if err != nil {
		return err
	}

	err = xproto.CreateWindowChecked(
		conn,
		screen.RootDepth,
		win,
		screen.Root,
		0, 0,
		uint16(w), uint16(h),
		0,
		xproto.WindowClassInputOutput,
		screen.RootVisual,
		xproto.CwBackPixel|xproto.CwOverrideRedirect|xproto.CwEventMask,
		[]uint32{
			screen.BlackPixel,
			1, // OverrideRedirect: WM(XFCE/KDE)を無視して最前面フルスクリーン
			xproto.EventMaskExposure | xproto.EventMaskKeyPress,
		},
	).Check()
	if err != nil {
		return err
	}
	defer xproto.DestroyWindow(conn, win)

	xproto.MapWindow(conn, win)
	xproto.ConfigureWindow(conn, win, xproto.ConfigWindowStackMode, []uint32{xproto.StackModeAbove})

	// キーボードとマウスを完全グラブ（最大3秒リトライ）
	for i := 0; i < 60; i++ {
		kb, _ := xproto.GrabKeyboard(conn, true, win, xproto.TimeCurrentTime, xproto.GrabModeAsync, xproto.GrabModeAsync).Reply()
		ptr, _ := xproto.GrabPointer(conn, true, win, 0, xproto.GrabModeAsync, xproto.GrabModeAsync, win, 0, xproto.TimeCurrentTime).Reply()
		if kb != nil && kb.Status == xproto.GrabStatusSuccess && ptr != nil && ptr.Status == xproto.GrabStatusSuccess {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	defer xproto.UngrabPointer(conn, xproto.TimeCurrentTime)
	defer xproto.UngrabKeyboard(conn, xproto.TimeCurrentTime)

	gc, err := xproto.NewGcontextId(conn)
	if err != nil {
		return err
	}
	xproto.CreateGC(conn, gc, xproto.Drawable(win), 0, nil)
	defer xproto.FreeGC(conn, gc)

	renderer := NewRenderer()

	go func() {
		for {
			if _, evErr := conn.WaitForEvent(); evErr != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		rem := time.Until(until)
		if rem <= 0 {
			return nil
		}
		bgra := renderer.RenderBGRA(w, h, title, message, total, rem)
		putImageStrips(conn, win, gc, screen.RootDepth, w, h, bgra)
		<-ticker.C
	}
}

func putImageStrips(conn *xgb.Conn, win xproto.Window, gc xproto.Gcontext, depth byte, w, h int, bgra []byte) {
	const stripH = 16
	stride := w * 4
	for y := 0; y < h; y += stripH {
		ch := stripH
		if y+ch > h {
			ch = h - y
		}
		start := y * stride
		end := (y + ch) * stride
		_ = xproto.PutImageChecked(
			conn,
			xproto.ImageFormatZPixmap,
			xproto.Drawable(win),
			gc,
			uint16(w), uint16(ch),
			0, int16(y),
			0,
			depth,
			bgra[start:end],
		).Check()
	}
}
