package locker

/*
#cgo LDFLAGS: -lwayland-client
#include "wayland_lock.h"
*/
import "C"
import (
	"fmt"
	"time"
	"unsafe"

	"dwyt/internal/config"
)

func LockWayland(until time.Time, total time.Duration, title, message string) error {
	ctx := C.wl_lock_start()
	if ctx == nil {
		return fmt.Errorf("wayland ext-session-lock-v1 is not available on this compositor")
	}
	defer C.wl_lock_finish(ctx)

	renderer := NewRenderer()
	count := int(C.wl_lock_surface_count(ctx))

	for {
		rem := time.Until(until)
		if rem <= 0 {
			return nil
		}
		if C.wl_lock_is_finished(ctx) != 0 {
			return fmt.Errorf("lock session terminated by compositor")
		}

		for i := 0; i < count; i++ {
			var cw, ch C.int
			if C.wl_lock_get_surface_size(ctx, C.int(i), &cw, &ch) != 0 {
				bgra := renderer.RenderBGRA(int(cw), int(ch), title, message, total, rem)
				if len(bgra) > 0 {
					C.wl_lock_draw_bgra(ctx, C.int(i), (*C.uint8_t)(unsafe.Pointer(&bgra[0])), C.int(len(bgra)))
				}
			}
		}

		if C.wl_lock_poll_and_dispatch(ctx, 250) < 0 {
			return fmt.Errorf("wayland display disconnected")
		}
	}
}

// EngageLock は環境に応じて X11 / Wayland のロッカーを起動する
func EngageLock(cfg *config.Config, until time.Time, total time.Duration) error {
	ds := cfg.DisplayServer
	if ds != config.DisplayX11 && ds != config.DisplayWayland {
		ds, _ = config.DetectDisplayServer()
	}
	if ds == config.DisplayWayland {
		err := LockWayland(until, total, cfg.LockTitle, cfg.LockMessage)
		if err == nil {
			return nil
		}
		if xErr := LockX11(until, total, cfg.LockTitle, cfg.LockMessage); xErr == nil {
			return nil
		}
		return err
	}
	return LockX11(until, total, cfg.LockTitle, cfg.LockMessage)
}
