package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type DisplayServer string

const (
	DisplayX11     DisplayServer = "x11"
	DisplayWayland DisplayServer = "wayland"
)

type Config struct {
	Language          string        `json:"language"`
	DisplayServer     DisplayServer `json:"display_server"`
	Timezone          string        `json:"timezone"`
	DailyLimitMinutes int           `json:"daily_limit_minutes"` // 1日の上限時間(分)
	ResetTime         string        `json:"reset_time"`          // 1日のリセット時刻 "HH:MM"
	ScheduleEnabled   bool          `json:"schedule_enabled"`
	BanStart          string        `json:"ban_start"`
	BanEnd            string        `json:"ban_end"`
	EnableGUINotify   bool          `json:"enable_gui_notify"`
	NotifyIntervals   []int         `json:"notify_intervals"`
	NotifyMessage     string        `json:"notify_message"`
	LockNotifyMessage string        `json:"lock_notify_message"`
	LockTitle         string        `json:"lock_title"`
	LockMessage       string        `json:"lock_message"`
	StrictExitLevel   int           `json:"strict_exit_level"`
	AutoStartDaemon   bool          `json:"auto_start_daemon"`
}

func Default() *Config {
	ds, _ := DetectDisplayServer()
	return &Config{
		Language:          "ja",
		DisplayServer:     ds,
		Timezone:          "auto",
		DailyLimitMinutes: 120,
		ResetTime:         "00:00",
		ScheduleEnabled:   false,
		BanStart:          "23:00",
		BanEnd:            "06:00",
		EnableGUINotify:   true,
		NotifyIntervals:   []int{10, 5, 3, 1},
		NotifyMessage:     "本日の残り時間はあと {min} 分です",
		LockNotifyMessage: "本日の上限時間に達しました。端末をロックします。",
		LockTitle:         "",
		LockMessage:       "時間になったため、今日は端末を使えません。",
		StrictExitLevel:   3,
		AutoStartDaemon:   true,
	}
}

func DataDir() string {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share")
	}
	p := filepath.Join(dir, "dwyt")
	_ = os.MkdirAll(p, 0700)
	return p
}

func ConfigDir() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	p := filepath.Join(dir, "dwyt")
	_ = os.MkdirAll(p, 0700)
	return p
}

func ConfigPath() string {
	return filepath.Join(ConfigDir(), "config.json")
}

func Load() (*Config, error) {
	b, err := os.ReadFile(ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return Default(), nil
		}
		return nil, err
	}
	cfg := Default()
	if err := json.Unmarshal(b, cfg); err != nil {
		return nil, err
	}
	if cfg.DailyLimitMinutes <= 0 {
		cfg.DailyLimitMinutes = 120
	}
	if _, _, err := ParseHHMM(cfg.ResetTime); err != nil {
		cfg.ResetTime = "00:00"
	}
	cfg.StrictExitLevel = 3
	return cfg, nil
}

func (c *Config) Save() error {
	c.StrictExitLevel = 3
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), b, 0600)
}

func DetectDisplayServer() (DisplayServer, string) {
	de := os.Getenv("XDG_CURRENT_DESKTOP")
	if de == "" {
		de = "Unknown"
	}
	sessionType := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	if sessionType == "wayland" || os.Getenv("WAYLAND_DISPLAY") != "" {
		return DisplayWayland, de
	}
	return DisplayX11, de
}

type TimezoneInfo struct {
	ZoneName  string
	UTCOffset string
	LocalTime time.Time
	UTCTime   time.Time
}

func DetectSystemTimezone() TimezoneInfo {
	now := time.Now()
	_, offsetSec := now.Zone()
	sign := "+"
	if offsetSec < 0 {
		sign = "-"
		offsetSec = -offsetSec
	}
	offH := offsetSec / 3600
	offM := (offsetSec % 3600) / 60
	utcOff := fmt.Sprintf("UTC%s%02d:%02d", sign, offH, offM)

	zoneName := now.Location().String()
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		const marker = "zoneinfo/"
		if idx := strings.Index(target, marker); idx != -1 {
			zoneName = target[idx+len(marker):]
		}
	}
	if zoneName == "Local" {
		z, _ := now.Zone()
		zoneName = z
	}

	return TimezoneInfo{
		ZoneName:  zoneName,
		UTCOffset: utcOff,
		LocalTime: now,
		UTCTime:   now.UTC(),
	}
}

func (c *Config) Location() *time.Location {
	if c.Timezone == "" || c.Timezone == "auto" {
		return time.Local
	}
	if loc, err := time.LoadLocation(c.Timezone); err == nil {
		return loc
	}
	return time.Local
}

func (c *Config) FormatNotifyBody(remMin int) string {
	msg := c.NotifyMessage
	if strings.TrimSpace(msg) == "" {
		msg = "{min} min remaining"
	}
	msg = strings.ReplaceAll(msg, "{min}", strconv.Itoa(remMin))
	return msg
}

func ParseIntervals(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	var res []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("invalid")
		}
		res = append(res, v)
	}
	if len(res) == 0 {
		return nil, fmt.Errorf("empty")
	}
	return res, nil
}

func FormatIntervals(list []int) string {
	var strs []string
	for _, v := range list {
		strs = append(strs, strconv.Itoa(v))
	}
	return strings.Join(strs, ",")
}

func ParseHHMM(s string) (int, int, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("HH:MM")
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, fmt.Errorf("00:00 - 23:59")
	}
	return h, m, nil
}

// LogicalDay はリセット時刻を考慮した「今日の日付(YYYY-MM-DD)」を返す
func LogicalDay(now time.Time, resetStr string) string {
	rh, rm, err := ParseHHMM(resetStr)
	if err != nil {
		rh, rm = 0, 0
	}
	todayReset := time.Date(now.Year(), now.Month(), now.Day(), rh, rm, 0, 0, now.Location())
	if now.Before(todayReset) {
		return now.AddDate(0, 0, -1).Format("2006-01-02")
	}
	return now.Format("2006-01-02")
}

// NextResetTime は次のリセット時刻を返す
func NextResetTime(now time.Time, resetStr string) time.Time {
	rh, rm, err := ParseHHMM(resetStr)
	if err != nil {
		rh, rm = 0, 0
	}
	todayReset := time.Date(now.Year(), now.Month(), now.Day(), rh, rm, 0, 0, now.Location())
	if now.Before(todayReset) {
		return todayReset
	}
	return todayReset.AddDate(0, 0, 1)
}

func ScheduleWindow(now time.Time, startStr, endStr string) (inBan bool, nextStart, unlockAt time.Time, err error) {
	sh, sm, err := ParseHHMM(startStr)
	if err != nil {
		return false, time.Time{}, time.Time{}, err
	}
	eh, em, err := ParseHHMM(endStr)
	if err != nil {
		return false, time.Time{}, time.Time{}, err
	}
	startMin := sh*60 + sm
	endMin := eh*60 + em
	if startMin == endMin {
		return false, time.Time{}, time.Time{}, nil
	}

	todayAt := func(h, m int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	}
	nowMin := now.Hour()*60 + now.Minute()

	if startMin < endMin {
		if nowMin >= startMin && nowMin < endMin {
			return true, time.Time{}, todayAt(eh, em), nil
		}
		ns := todayAt(sh, sm)
		if nowMin >= endMin {
			ns = ns.AddDate(0, 0, 1)
		}
		return false, ns, time.Time{}, nil
	}

	if nowMin >= startMin {
		return true, time.Time{}, todayAt(eh, em).AddDate(0, 0, 1), nil
	}
	if nowMin < endMin {
		return true, time.Time{}, todayAt(eh, em), nil
	}
	return false, todayAt(sh, sm), time.Time{}, nil
}
