package notify

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

var (
	mu           sync.Mutex
	lastNotifyID uint32
)

// Send は XFCE / KDE 共通の org.freedesktop.Notifications へ通知を送る
func Send(summary, body string, urgent bool) error {
	mu.Lock()
	defer mu.Unlock()

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}
	defer conn.Close()

	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	urgency := byte(1)
	if urgent {
		urgency = byte(2)
	}
	hints := map[string]dbus.Variant{
		"urgency": dbus.MakeVariant(urgency),
	}

	var id uint32
	call := obj.Call(
		"org.freedesktop.Notifications.Notify",
		0,
		"Dwyt",
		lastNotifyID,
		"appointment-soon",
		summary,
		body,
		[]string{},
		hints,
		int32(5000),
	)
	if call.Err != nil {
		return call.Err
	}
	if err := call.Store(&id); err == nil {
		lastNotifyID = id
	}
	return nil
}
