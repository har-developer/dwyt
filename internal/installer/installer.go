package installer

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"dwyt/internal/challenge"
	"dwyt/internal/config"
	"dwyt/internal/i18n"
	"dwyt/internal/storage"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

func setupTheme() *huh.Theme {
	accent := lipgloss.Color("39")
	t := huh.ThemeBase()
	t.Focused.Base = t.Focused.Base.BorderForeground(accent)
	t.Focused.Title = t.Focused.Title.Foreground(accent).Bold(true)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(accent).Bold(true)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(accent).Bold(true)
	return t
}

func Run() error {
	return runConfigFlow(true)
}

func Settings() error {
	st, _ := storage.LoadState()
	cfg, _ := config.Load()
	dict := i18n.Get(cfg.Language)

	if st.Status == storage.StatusLocked {
		return fmt.Errorf("%s", dict.SettingsLockedErr)
	}
	return runConfigFlow(false)
}

func runConfigFlow(isInstall bool) error {
	oldCfg, err := config.Load()
	if err != nil {
		oldCfg = config.Default()
	}
	cfg := *oldCfg
	cfg.NotifyIntervals = append([]int(nil), oldCfg.NotifyIntervals...)

	accentStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	barStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	bold := lipgloss.NewStyle().Bold(true)
	theme := setupTheme()

	fmt.Println(barStyle.Render("────────────────────────────────────────"))
	if isInstall {
		fmt.Println(accentStyle.Render("  DWYT SETUP MODE"))
	} else {
		fmt.Println(accentStyle.Render("  DWYT SETTINGS"))
	}
	fmt.Println(barStyle.Render("────────────────────────────────────────"))

	err = huh.NewSelect[string]().
		Title("Language / 言語").
		Options(
			huh.NewOption("日本語", "ja"),
			huh.NewOption("English", "en"),
		).
		Value(&cfg.Language).
		WithTheme(theme).
		Run()
	if err != nil {
		return err
	}

	dict := i18n.Get(cfg.Language)
	def := config.Default()

	if cfg.Language == "en" {
		if cfg.NotifyMessage == def.NotifyMessage {
			cfg.NotifyMessage = dict.DefaultNotifyMsg
		}
		if cfg.LockNotifyMessage == def.LockNotifyMessage {
			cfg.LockNotifyMessage = dict.DefaultLockNotifyMsg
		}
		if cfg.LockMessage == def.LockMessage {
			cfg.LockMessage = dict.DefaultLockScreenMsg
		}
	}

	detectedDS, detectedDE := config.DetectDisplayServer()
	tzInfo := config.DetectSystemTimezone()

	fmt.Print("\033[H\033[2J")
	fmt.Println(barStyle.Render("────────────────────────────────────────"))
	if isInstall {
		fmt.Println(accentStyle.Render("  " + dict.SetupTitle))
	} else {
		fmt.Println(accentStyle.Render("  " + dict.SettingsTitle))
	}
	fmt.Println(dim.Render("  " + fmt.Sprintf(dict.EnvFormat, detectedDS, detectedDE)))
	fmt.Println(dim.Render("  " + fmt.Sprintf(
		dict.TzInfoFormat,
		tzInfo.ZoneName,
		tzInfo.UTCOffset,
		tzInfo.LocalTime.Format("15:04:05"),
		tzInfo.UTCTime.Format("15:04:05"),
	)))
	fmt.Println(barStyle.Render("────────────────────────────────────────\n"))

	limitStr := strconv.Itoa(cfg.DailyLimitMinutes)
	dsStr := string(cfg.DisplayServer)
	if dsStr != string(config.DisplayX11) && dsStr != string(config.DisplayWayland) {
		dsStr = string(detectedDS)
	}
	intervalsStr := config.FormatIntervals(cfg.NotifyIntervals)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(dict.DisplayModeLabel).
				Options(
					huh.NewOption("x11", "x11"),
					huh.NewOption("wayland", "wayland"),
				).
				Value(&dsStr),
		),
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(dict.TzModeLabel).
				Options(
					huh.NewOption(fmt.Sprintf(dict.TzAutoOptionFmt, tzInfo.ZoneName, tzInfo.UTCOffset), "auto"),
					huh.NewOption("Asia/Tokyo (UTC+09:00)", "Asia/Tokyo"),
					huh.NewOption("UTC (UTC+00:00)", "UTC"),
				).
				Value(&cfg.Timezone),
		),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.DailyLimitLabel).
				Value(&limitStr).
				Validate(func(s string) error { return validatePositiveInt(s, dict.ErrInvalidInt) }),
		),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.ResetTimeLabel).
				Value(&cfg.ResetTime).
				Validate(func(s string) error {
					if _, _, err := config.ParseHHMM(s); err != nil {
						return fmt.Errorf("%s", dict.ErrInvalidTime)
					}
					return nil
				}),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title(dict.ScheduleEnableLabel).
				Affirmative(dict.YesLabel).
				Negative(dict.NoLabel).
				Value(&cfg.ScheduleEnabled),
		),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.BanStartLabel).
				Value(&cfg.BanStart).
				Validate(func(s string) error {
					if _, _, err := config.ParseHHMM(s); err != nil {
						return fmt.Errorf("%s", dict.ErrInvalidTime)
					}
					return nil
				}),
		).WithHideFunc(func() bool { return !cfg.ScheduleEnabled }),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.BanEndLabel).
				Value(&cfg.BanEnd).
				Validate(func(s string) error {
					if _, _, err := config.ParseHHMM(s); err != nil {
						return fmt.Errorf("%s", dict.ErrInvalidTime)
					}
					return nil
				}),
		).WithHideFunc(func() bool { return !cfg.ScheduleEnabled }),
		huh.NewGroup(
			huh.NewConfirm().
				Title(dict.GUINotifyLabel).
				Affirmative(dict.YesLabel).
				Negative(dict.NoLabel).
				Value(&cfg.EnableGUINotify),
		),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.NotifyIntervalsLabel).
				Value(&intervalsStr).
				Validate(func(s string) error {
					if _, err := config.ParseIntervals(s); err != nil {
						return fmt.Errorf("%s", dict.ErrInvalidIntervals)
					}
					return nil
				}),
		).WithHideFunc(func() bool { return !cfg.EnableGUINotify }),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.NotifyMessageLabel).
				Value(&cfg.NotifyMessage),
		).WithHideFunc(func() bool { return !cfg.EnableGUINotify }),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.LockNotifyMsgLabel).
				Value(&cfg.LockNotifyMessage),
		).WithHideFunc(func() bool { return !cfg.EnableGUINotify }),
		huh.NewGroup(
			huh.NewInput().
				Title(dict.LockMsgLabel).
				Value(&cfg.LockMessage),
		),
		huh.NewGroup(
			huh.NewConfirm().
				Title(dict.SystemdLabel).
				Affirmative(dict.YesLabel).
				Negative(dict.NoLabel).
				Value(&cfg.AutoStartDaemon),
		).WithHideFunc(func() bool { return !isInstall }),
	).WithTheme(theme)

	if err := form.Run(); err != nil {
		return err
	}

	cfg.DisplayServer = config.DisplayServer(dsStr)
	cfg.DailyLimitMinutes, _ = strconv.Atoi(limitStr)
	cfg.ResetTime = strings.TrimSpace(cfg.ResetTime)
	cfg.BanStart = strings.TrimSpace(cfg.BanStart)
	cfg.BanEnd = strings.TrimSpace(cfg.BanEnd)
	if parsed, pErr := config.ParseIntervals(intervalsStr); pErr == nil {
		cfg.NotifyIntervals = parsed
	}
	cfg.StrictExitLevel = 3

	if !isInstall && isRelaxingRestriction(oldCfg, &cfg) {
		fmt.Println("\n" + bold.Render(dict.SettingsRelaxPrompt))
		ok, _ := challenge.VerifyWithBrowser(36, dict.ExitTypePrompt, dict)
		if !ok {
			fmt.Println(dim.Render(dict.CancelledLabel))
			return nil
		}
	}

	if isInstall {
		targetBin := resolveBinaryPath()
		if err := applyInstall(&cfg, targetBin); err != nil {
			return err
		}
		fmt.Println(bold.Render(dict.InstallDone))
		fmt.Println(dim.Render("config: " + config.ConfigPath()))
		fmt.Println(dim.Render("binary: " + targetBin))
	} else {
		if err := cfg.Save(); err != nil {
			return err
		}
		fmt.Println(bold.Render(dict.SettingsUpdated))
	}
	return nil
}

func isRelaxingRestriction(oldCfg, newCfg *config.Config) bool {
	if newCfg.DailyLimitMinutes > oldCfg.DailyLimitMinutes {
		return true
	}
	if oldCfg.ScheduleEnabled && !newCfg.ScheduleEnabled {
		return true
	}
	if oldCfg.ScheduleEnabled && (oldCfg.BanStart != newCfg.BanStart || oldCfg.BanEnd != newCfg.BanEnd) {
		return true
	}
	if oldCfg.ResetTime != newCfg.ResetTime || oldCfg.Timezone != newCfg.Timezone {
		return true
	}
	return false
}

func validatePositiveInt(s, errMsg string) error {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || v <= 0 {
		return fmt.Errorf("%s", errMsg)
	}
	return nil
}

func resolveBinaryPath() string {
	exe, err := os.Executable()
	if err == nil {
		if exe == "/usr/bin/dwyt" || exe == "/usr/local/bin/dwyt" {
			return exe
		}
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "bin", "dwyt")
}

func applyInstall(cfg *config.Config, binPath string) error {
	if err := cfg.Save(); err != nil {
		return err
	}

	exe, err := os.Executable()
	if err == nil && exe != binPath && binPath != "/usr/bin/dwyt" && binPath != "/usr/local/bin/dwyt" {
		_ = os.MkdirAll(filepath.Dir(binPath), 0755)
		if data, readErr := os.ReadFile(exe); readErr == nil {
			_ = os.WriteFile(binPath, data, 0755)
		}
	}

	if !cfg.AutoStartDaemon {
		return nil
	}

	home, _ := os.UserHomeDir()
	unitDir := filepath.Join(home, ".config", "systemd", "user")
	if err := os.MkdirAll(unitDir, 0755); err != nil {
		return err
	}

	unitContent := fmt.Sprintf(`[Unit]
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
`, binPath)

	unitPath := filepath.Join(unitDir, "dwyt.service")
	if err := os.WriteFile(unitPath, []byte(unitContent), 0644); err != nil {
		return err
	}

	_ = exec.Command("systemctl", "--user", "import-environment",
		"DISPLAY", "WAYLAND_DISPLAY", "XDG_CURRENT_DESKTOP",
		"XDG_SESSION_TYPE", "DBUS_SESSION_BUS_ADDRESS",
	).Run()

	_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	return exec.Command("systemctl", "--user", "enable", "--now", "dwyt.service").Run()
}

func Uninstall() error {
	signal.Ignore(syscall.SIGINT, syscall.SIGTERM)

	cfg, _ := config.Load()
	dict := i18n.Get(cfg.Language)
	st, _ := storage.LoadState()
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	bold := lipgloss.NewStyle().Bold(true)
	theme := huh.ThemeBase()

	if st.Status == storage.StatusLocked {
		return fmt.Errorf("%s", dict.UninstallActiveErr)
	}

	fmt.Println(bold.Render(dict.UninstallTitle))

	logs, _ := storage.ReadLogs()
	var totalMin float64
	for _, l := range logs {
		totalMin += l.DurationMin
	}
	if st.ActiveSec > 0 {
		totalMin += st.ActiveSec / 60.0
	}
	fmt.Println(dim.Render(fmt.Sprintf(dict.UninstallRecordedFmt, len(logs)+1, totalMin)))

	for _, msg := range dict.UninstallConfirms {
		ok := false
		err := huh.NewConfirm().
			Title(msg).
			Affirmative(dict.YesLabel).
			Negative(dict.NoLabel).
			Value(&ok).
			WithTheme(theme).
			Run()
		if err != nil || !ok {
			fmt.Println(dim.Render(dict.CancelledLabel))
			return nil
		}
	}

	if ok := runIdleCooldown(60, dict); !ok {
		fmt.Println(dim.Render("\n" + dict.CancelledLabel))
		return nil
	}

	ok, _ := challenge.VerifyWithBrowser(80, dict.ExitTypePrompt, dict)
	if !ok {
		return nil
	}

	return runSlowRemoval(dict)
}

func runSlowRemoval(dict i18n.Dict) error {
	fmt.Println()
	thresholds := []int{15, 38, 55, 72, 89, 99, 100}
	delays := []time.Duration{
		1200 * time.Millisecond,
		1300 * time.Millisecond,
		1500 * time.Millisecond,
		1400 * time.Millisecond,
		1600 * time.Millisecond,
		2000 * time.Millisecond,
		3000 * time.Millisecond,
	}

	pct := 0
	for idx, until := range thresholds {
		label := dict.SlowSteps[idx]
		delay := delays[idx]
		for pct < until {
			pct++
			fmt.Printf("\r\033[K%s [%3d%%]", label, pct)
			time.Sleep(delay)

			switch pct {
			case 15:
				time.Sleep(8 * time.Second)
			case 38:
				time.Sleep(15 * time.Second)
			case 55:
				time.Sleep(12 * time.Second)
			case 72:
				time.Sleep(18 * time.Second)
			case 89:
				time.Sleep(25 * time.Second)
			case 97:
				time.Sleep(15 * time.Second)
			case 99:
				time.Sleep(40 * time.Second)
			}
		}
	}

	// 100%に到達してから一括で実ファイルを削除する
	flagPath := filepath.Join(config.DataDir(), ".uninstalling")
	_ = os.WriteFile(flagPath, []byte("1"), 0600)
	disableSystemdUnit()
	removeBinaries()
	_ = os.RemoveAll(config.ConfigDir())
	_ = os.RemoveAll(config.DataDir())

	fmt.Println("\n" + dict.UninstallDone)
	return nil
}

func disableSystemdUnit() {
	home, _ := os.UserHomeDir()
	unitPath := filepath.Join(home, ".config", "systemd", "user", "dwyt.service")
	if _, err := os.Stat(unitPath); err == nil {
		safeUnit := `[Unit]
Description=dwyt daemon (uninstalling)

[Service]
Type=simple
ExecStart=/bin/true
Restart=no
`
		_ = os.WriteFile(unitPath, []byte(safeUnit), 0644)
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
		_ = exec.Command("systemctl", "--user", "disable", "--now", "dwyt.service").Run()
		_ = os.Remove(unitPath)
		_ = exec.Command("systemctl", "--user", "daemon-reload").Run()
	}
}

func removeBinaries() {
	home, _ := os.UserHomeDir()
	_ = os.Remove(filepath.Join(home, ".local", "bin", "dwyt"))

	for _, sysBin := range []string{"/usr/local/bin/dwyt", "/usr/bin/dwyt"} {
		if _, err := os.Stat(sysBin); err == nil {
			cmd := exec.Command("sudo", "rm", "-f", sysBin)
			cmd.Stdin = os.Stdin
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			_ = cmd.Run()
		}
	}
}

type waitTickMsg time.Time

type waitModel struct {
	initial   int
	remaining int
	resetMsg  string
	cancelled bool
	dict      i18n.Dict
}

func (m waitModel) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return waitTickMsg(t) })
}

func (m waitModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			m.cancelled = true
			return m, tea.Quit
		}
		m.remaining = m.initial
		m.resetMsg = m.dict.CooldownResetMsg
		return m, nil
	case waitTickMsg:
		m.remaining--
		if m.remaining <= 0 {
			return m, tea.Quit
		}
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return waitTickMsg(t) })
	}
	return m, nil
}

func (m waitModel) View() string {
	dim := lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	s := "\n" + fmt.Sprintf(m.dict.CooldownWaitFmt, m.remaining) + "\n"
	if m.resetMsg != "" {
		s += dim.Render(m.resetMsg) + "\n"
	}
	s += dim.Render("\n" + m.dict.CooldownCancelHint + "\n")
	return s
}

func runIdleCooldown(sec int, dict i18n.Dict) bool {
	res, err := tea.NewProgram(waitModel{initial: sec, remaining: sec, dict: dict}).Run()
	if err != nil {
		return false
	}
	m := res.(waitModel)
	return !m.cancelled && m.remaining <= 0
}
