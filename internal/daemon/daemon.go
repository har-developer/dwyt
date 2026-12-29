package daemon

import (
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"dwyt/internal/config"
	"dwyt/internal/i18n"
	"dwyt/internal/notify"
	"dwyt/internal/storage"
)

func Run() {
	signal.Ignore(syscall.SIGINT, syscall.SIGHUP)

	var selfBytes []byte
	if exe, err := os.Executable(); err == nil {
		selfBytes, _ = os.ReadFile(exe)
	}

	lastSchedNotifyMin := -1

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if _, err := os.Stat(filepath.Join(config.DataDir(), ".uninstalling")); err == nil {
			return
		}

		cfg, err := config.Load()
		if err != nil {
			continue
		}

		ensureInstalledFiles(cfg, selfBytes)

		dict := i18n.Get(cfg.Language)
		loc := cfg.Location()

		lockMsgNotify := cfg.LockNotifyMessage
		if strings.TrimSpace(lockMsgNotify) == "" {
			lockMsgNotify = dict.LockStartNotify
		}

		var shouldLock bool
		var notifyTitle, notifyBody string
		var notifyUrgent, sendNotify bool
		var rolledOverEntry *storage.LogEntry

		_ = storage.UpdateState(func(st *storage.State) error {
			now := time.Now().In(loc)
			today := config.LogicalDay(now, cfg.ResetTime)

			// 日付（リセット時刻）を跨いだら、前日分を履歴に確定保存して新日を0から開始
			if st.CurrentDay != "" && st.CurrentDay != today {
				if st.ActiveSec > 0 {
					rolledOverEntry = &storage.LogEntry{
						Day:           st.CurrentDay,
						SavedAt:       now,
						DurationMin:   st.ActiveSec / 60.0,
						Bypassed:      st.Status == storage.StatusBypassed,
						AbortAttempts: st.AbortAttempts,
						AbortReason:   st.BypassReason,
					}
				}
				st.Status = storage.StatusTracking
				st.CurrentDay = today
				st.ActiveSec = 0
				st.LastTick = now
				st.LockEndAt = time.Time{}
				st.AbortAttempts = 0
				st.LastNotifiedMin = -1
				st.BypassReason = ""
				lastSchedNotifyMin = -1
			}

			if st.CurrentDay == "" {
				st.CurrentDay = today
			}
			if st.Status != storage.StatusTracking && st.Status != storage.StatusLocked && st.Status != storage.StatusBypassed {
				st.Status = storage.StatusTracking
			}

			// 起動中は自動で稼働秒数を積算（スリープ等の5秒以上の空白は加算しない）
			if !st.LastTick.IsZero() && st.Status != storage.StatusLocked {
				dt := now.Sub(st.LastTick)
				if dt > 0 && dt <= 5*time.Second {
					st.ActiveSec += dt.Seconds()
				}
			}
			st.LastTick = now

			inBan := false
			var nextBanStart, banUnlockAt time.Time
			if cfg.ScheduleEnabled {
				inBan, nextBanStart, banUnlockAt, _ = config.ScheduleWindow(now, cfg.BanStart, cfg.BanEnd)
			}

			if cfg.ScheduleEnabled && !inBan && !nextBanStart.IsZero() && cfg.EnableGUINotify && st.Status == storage.StatusTracking {
				remMin := int(math.Ceil(nextBanStart.Sub(now).Minutes()))
				if lastSchedNotifyMin != remMin && containsInt(cfg.NotifyIntervals, remMin) {
					sendNotify = true
					notifyTitle = dict.RemainingNotifySub
					notifyBody = fmt.Sprintf(dict.ScheduleNotifyBody, cfg.BanStart, remMin)
					notifyUrgent = remMin <= 1
					lastSchedNotifyMin = remMin
				}
			} else if inBan {
				lastSchedNotifyMin = -1
			}

			limitSec := float64(cfg.DailyLimitMinutes) * 60.0

			switch st.Status {
			case storage.StatusTracking:
				if inBan {
					if cfg.EnableGUINotify {
						sendNotify = true
						notifyTitle = dict.RemainingNotifySub
						notifyBody = dict.ScheduleLockNotify
						notifyUrgent = true
					}
					st.Status = storage.StatusLocked
					st.LockEndAt = banUnlockAt
					shouldLock = true
					return nil
				}

				remSec := limitSec - st.ActiveSec
				if remSec > 0 {
					remMin := int(math.Ceil(remSec / 60.0))
					if cfg.EnableGUINotify && st.LastNotifiedMin != remMin && containsInt(cfg.NotifyIntervals, remMin) {
						sendNotify = true
						notifyTitle = dict.RemainingNotifySub
						notifyBody = cfg.FormatNotifyBody(remMin)
						notifyUrgent = remMin <= 1
						st.LastNotifiedMin = remMin
					}
				} else {
					if cfg.EnableGUINotify {
						sendNotify = true
						notifyTitle = dict.RemainingNotifySub
						notifyBody = lockMsgNotify
						notifyUrgent = true
					}
					st.Status = storage.StatusLocked
					st.LockEndAt = config.NextResetTime(now, cfg.ResetTime)
					shouldLock = true
				}

			case storage.StatusLocked:
				// 上限超過状態ならロック解除予定をリセット時刻までに保つ
				if st.ActiveSec >= limitSec {
					nextReset := config.NextResetTime(now, cfg.ResetTime)
					if st.LockEndAt.IsZero() || nextReset.After(st.LockEndAt) {
						st.LockEndAt = nextReset
					}
				}
				if inBan && banUnlockAt.After(st.LockEndAt) {
					st.LockEndAt = banUnlockAt
				}

				if now.After(st.LockEndAt) {
					st.Status = storage.StatusTracking
					st.LockEndAt = time.Time{}
				} else {
					shouldLock = true
				}

			case storage.StatusBypassed:
				// 今日のみ制限解除済み（計測自体は継続、ロックはしない）
			}

			return nil
		})

		if rolledOverEntry != nil {
			_ = storage.AppendLog(*rolledOverEntry)
		}
		if sendNotify {
			_ = notify.Send(notifyTitle, notifyBody, notifyUrgent)
		}
		if shouldLock {
			if exe, err := os.Executable(); err == nil {
				cmd := exec.Command(exe, "lock")
				cmd.Env = buildDisplayEnv()
				_ = cmd.Run()
			}
			time.Sleep(300 * time.Millisecond)
		}
	}
}

// buildDisplayEnv は再起動直後など systemd --user 環境変数に DISPLAY/WAYLAND_DISPLAY が無い場合でも自動補完する
func buildDisplayEnv() []string {
	env := os.Environ()
	hasDisplay := os.Getenv("DISPLAY") != ""
	hasWayland := os.Getenv("WAYLAND_DISPLAY") != ""
	hasDBus := os.Getenv("DBUS_SESSION_BUS_ADDRESS") != ""

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = fmt.Sprintf("/run/user/%d", os.Getuid())
		env = append(env, "XDG_RUNTIME_DIR="+runtimeDir)
	}

	if !hasWayland {
		for _, sock := range []string{"wayland-0", "wayland-1"} {
			if _, err := os.Stat(filepath.Join(runtimeDir, sock)); err == nil {
				env = append(env, "WAYLAND_DISPLAY="+sock)
				break
			}
		}
	}
	if !hasDisplay {
		for _, disp := range []string{"0", "1"} {
			if _, err := os.Stat("/tmp/.X11-unix/X" + disp); err == nil {
				env = append(env, "DISPLAY=:"+disp)
				break
			}
		}
	}
	if !hasDBus {
		busPath := filepath.Join(runtimeDir, "bus")
		if _, err := os.Stat(busPath); err == nil {
			env = append(env, "DBUS_SESSION_BUS_ADDRESS=unix:path="+busPath)
		}
	}
	return env
}

func ensureInstalledFiles(cfg *config.Config, selfBytes []byte) {
	if !cfg.AutoStartDaemon {
		return
	}
	if _, err := os.Stat(config.ConfigPath()); err != nil {
		return
	}

	home, _ := os.UserHomeDir()
	localBin := filepath.Join(home, ".local", "bin", "dwyt")
	unitPath := filepath.Join(home, ".config", "systemd", "user", "dwyt.service")

	activeBin := ""
	for _, p := range []string{"/usr/bin/dwyt", "/usr/local/bin/dwyt", localBin} {
		if _, err := os.Stat(p); err == nil {
			activeBin = p
			break
		}
	}

	if activeBin == "" && len(selfBytes) > 0 {
		_ = os.MkdirAll(filepath.Dir(localBin), 0755)
		if err := os.WriteFile(localBin, selfBytes, 0755); err == nil {
			activeBin = localBin
		}
	}
	if activeBin == "" {
		return
	}

	needRewrite := false
	data, err := os.ReadFile(unitPath)
	if err != nil {
		needRewrite = true
	} else if !strings.Contains(string(data), "RefuseManualStop=yes") || !strings.Contains(string(data), activeBin) {
		needRewrite = true
	}

	if needRewrite {
		_ = os.MkdirAll(filepath.Dir(unitPath), 0755)
		unit := fmt.Sprintf(`[Unit]
Description=dwyt daemon
After=graphical-session.target
RefuseManualStop=yes

[Service]
Type=simple
ExecStart=%s daemon
Restart=always
RestartSec=1

[Install]
WantedBy=default.target
`, activeBin)
		if err := os.WriteFile(unitPath, []byte(unit), 0644); err == nil {
			_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
			_ = exec.Command("systemctl", "--user", "enable", "dwyt.service").Run()
		}
	}
}

func containsInt(list []int, target int) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}
