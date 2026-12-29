package tui

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"dwyt/internal/challenge"
	"dwyt/internal/config"
	"dwyt/internal/i18n"
	"dwyt/internal/installer"
	"dwyt/internal/storage"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

var (
	boldStyle = lipgloss.NewStyle().Bold(true)
	dimStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	monoTheme = huh.ThemeBase()
)

func Run() {
	signal.Ignore(syscall.SIGINT, syscall.SIGTERM)
	ensureDaemonRunning()

	for {
		cfg, _ := config.Load()
		dict := i18n.Get(cfg.Language)
		st, _ := storage.LoadState()

		fmt.Print("\033[H\033[2J")
		fmt.Println(boldStyle.Render(dict.AppTitle))
		printMiniStatus(cfg, st, dict)

		var choice string
		err := huh.NewSelect[string]().
			Title("").
			Options(
				huh.NewOption(dict.MenuStatus, "status"),
				huh.NewOption(dict.MenuReport, "report"),
				huh.NewOption(dict.MenuSettings, "settings"),
				huh.NewOption(dict.MenuStop, "stop"),
				huh.NewOption(dict.MenuQuit, "quit"),
			).
			Value(&choice).
			WithTheme(monoTheme).
			Run()

		if err != nil {
			continue
		}

		switch choice {
		case "status":
			runLiveStatus(cfg, dict)
		case "report":
			PrintReport(cfg)
			fmt.Print(dimStyle.Render("\n" + dict.EnterHint))
			fmt.Scanln()
		case "settings":
			if err := installer.Settings(); err != nil {
				fmt.Println(dimStyle.Render("\n" + err.Error()))
				time.Sleep(1500 * time.Millisecond)
			} else {
				time.Sleep(800 * time.Millisecond)
			}
		case "stop":
			handleForceStop(cfg, dict)
		case "quit":
			return
		}
	}
}

func printMiniStatus(cfg *config.Config, st *storage.State, dict i18n.Dict) {
	switch st.Status {
	case storage.StatusBypassed:
		fmt.Println(dimStyle.Render(fmt.Sprintf(dict.StatusLineBypassed, dict.StatusBypassed, st.ActiveSec/60.0)))
	case storage.StatusLocked:
		rem := time.Until(st.LockEndAt).Round(time.Second)
		if rem < 0 {
			rem = 0
		}
		fmt.Println(dimStyle.Render(fmt.Sprintf(dict.StatusLocked, st.LockEndAt.Format("15:04:05"), rem)))
	default:
		rem := time.Duration(cfg.DailyLimitMinutes)*time.Minute - time.Duration(st.ActiveSec)*time.Second
		if rem < 0 {
			rem = 0
		}
		fmt.Println(dimStyle.Render(fmt.Sprintf(dict.StatusLineWork, dict.StatusTracking, st.ActiveSec/60.0, cfg.DailyLimitMinutes, rem.Round(time.Second))))
	}

	if cfg.ScheduleEnabled {
		tzInfo := config.DetectSystemTimezone()
		tzLabel := tzInfo.UTCOffset
		if cfg.Timezone != "" && cfg.Timezone != "auto" {
			tzLabel = cfg.Timezone
		}
		fmt.Println(dimStyle.Render(fmt.Sprintf(dict.ScheduleSummaryFmt, cfg.BanStart, cfg.BanEnd, tzLabel)))
	} else {
		fmt.Println()
	}
}

func StopDirect(cfg *config.Config) {
	signal.Ignore(syscall.SIGINT, syscall.SIGTERM)
	handleForceStop(cfg, i18n.Get(cfg.Language))
}

func PrintStatus(cfg *config.Config) {
	dict := i18n.Get(cfg.Language)
	st, _ := storage.LoadState()
	unit := "min"
	if cfg.Language == "ja" {
		unit = "分"
	}

	switch st.Status {
	case storage.StatusBypassed:
		fmt.Printf("%s | %s: %.1f %s\n", dict.StatusBypassed, dict.UsedLabel, st.ActiveSec/60.0, unit)
	case storage.StatusLocked:
		rem := time.Until(st.LockEndAt).Round(time.Second)
		if rem < 0 {
			rem = 0
		}
		fmt.Printf(dict.StatusLocked, st.LockEndAt.Format("15:04:05"), rem)
	default:
		rem := time.Duration(cfg.DailyLimitMinutes)*time.Minute - time.Duration(st.ActiveSec)*time.Second
		if rem < 0 {
			rem = 0
		}
		fmt.Printf("%s | %s: %.1f / %d %s | %s: %s\n",
			dict.StatusTracking, dict.UsedLabel, st.ActiveSec/60.0, cfg.DailyLimitMinutes, unit, dict.RemainingLabel, rem.Round(time.Second))
	}
	if cfg.ScheduleEnabled {
		tzInfo := config.DetectSystemTimezone()
		fmt.Printf(dict.ScheduleSummaryFmt, cfg.BanStart, cfg.BanEnd, tzInfo.UTCOffset)
	}
}

func ensureDaemonRunning() {
	if _, err := os.Stat(config.ConfigPath()); err != nil {
		return
	}
	if exec.Command("systemctl", "--user", "is-active", "--quiet", "dwyt.service").Run() == nil {
		return
	}
	if exec.Command("systemctl", "--user", "start", "dwyt.service").Run() == nil {
		return
	}
	if exe, err := os.Executable(); err == nil {
		cmd := exec.Command(exe, "daemon")
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		_ = cmd.Start()
	}
}

func handleForceStop(cfg *config.Config, dict i18n.Dict) {
	st, _ := storage.LoadState()
	if st.Status != storage.StatusTracking {
		fmt.Println(dimStyle.Render("\n" + dict.NotTrackingMsg))
		time.Sleep(1200 * time.Millisecond)
		return
	}

	_ = storage.UpdateState(func(s *storage.State) error {
		s.AbortAttempts++
		return nil
	})

	fmt.Println("\n" + boldStyle.Render(dict.ExitBlockedTitle))

	confirms := []string{dict.ExitConfirm1, dict.ExitConfirm2, dict.ExitConfirm3}
	for _, msg := range confirms {
		proceed := false
		err := huh.NewConfirm().
			Title(msg).
			Affirmative(dict.YesLabel).
			Negative(dict.NoLabel).
			Value(&proceed).
			WithTheme(monoTheme).
			Run()
		if err != nil || !proceed {
			return
		}
	}

	ok, retries := challenge.VerifyWithBrowser(36, dict.ExitTypePrompt, dict)
	if retries > 0 {
		_ = storage.UpdateState(func(s *storage.State) error {
			s.AbortAttempts += retries
			return nil
		})
	}
	if !ok {
		return
	}

	a, b := 37, 19
	var ansStr string
	err := huh.NewInput().
		Title(fmt.Sprintf("%d * %d + 14 =", a, b)).
		Value(&ansStr).
		Validate(func(s string) error {
			if strings.TrimSpace(s) != strconv.Itoa(a*b+14) {
				return fmt.Errorf("%s", dict.WrongMathErr)
			}
			return nil
		}).
		WithTheme(monoTheme).
		Run()
	if err != nil {
		return
	}

	reason := ""
	err = huh.NewInput().
		Title(dict.ExitReasonPrompt).
		Value(&reason).
		Validate(func(s string) error {
			if len([]rune(strings.TrimSpace(s))) < 15 {
				return fmt.Errorf("%s", dict.MinCharsErr)
			}
			return nil
		}).
		WithTheme(monoTheme).
		Run()
	if err != nil {
		return
	}

	_ = storage.UpdateState(func(s *storage.State) error {
		if s.Status != storage.StatusTracking {
			return nil
		}
		s.Status = storage.StatusBypassed
		s.BypassReason = strings.TrimSpace(reason)
		return nil
	})
}

type tickMsg time.Time

type statusModel struct {
	cfg  *config.Config
	dict i18n.Dict
	prog progress.Model
}

func (m statusModel) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m statusModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "esc" {
			return m, tea.Quit
		}
	case tickMsg:
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg { return tickMsg(t) })
	}
	return m, nil
}

func (m statusModel) View() string {
	st, _ := storage.LoadState()
	cfg, _ := config.Load()
	now := time.Now().In(cfg.Location())
	nextReset := config.NextResetTime(now, cfg.ResetTime)

	unit := "min"
	if cfg.Language == "ja" {
		unit = "分"
	}

	usedMin := st.ActiveSec / 60.0
	limitMin := float64(cfg.DailyLimitMinutes)
	rem := time.Duration(limitMin*float64(time.Minute)) - time.Duration(st.ActiveSec)*time.Second
	if rem < 0 {
		rem = 0
	}
	pct := usedMin / limitMin
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}

	statusWord := m.dict.StatusTracking
	if st.Status == storage.StatusBypassed {
		statusWord = m.dict.StatusBypassed
	} else if st.Status == storage.StatusLocked {
		statusWord = m.dict.StatusLockedWord
	}

	return fmt.Sprintf(
		"\n%-14s %s\n%-14s %.1f / %d %s\n%-14s %s\n%-14s %s\n%-14s %d\n\n%s\n\n%s\n",
		"dwyt:", statusWord,
		m.dict.UsedLabel+":", usedMin, cfg.DailyLimitMinutes, unit,
		m.dict.RemainingLabel+":", boldStyle.Render(rem.Round(time.Second).String()),
		m.dict.ResetAtLabel+":", nextReset.Format("01/02 15:04"),
		m.dict.AbortsLabel+":", st.AbortAttempts,
		m.prog.ViewAs(pct),
		dimStyle.Render(m.dict.BackHint),
	)
}

func runLiveStatus(cfg *config.Config, dict i18n.Dict) {
	p := progress.New(progress.WithSolidFill("#888888"))
	m := statusModel{cfg: cfg, dict: dict, prog: p}
	_, _ = tea.NewProgram(m).Run()
}

func PrintReport(cfg *config.Config) {
	logs, _ := storage.ReadLogs()
	st, _ := storage.LoadState()

	// 今日の現在進行中データもリアルタイムに合算表示する
	if st.CurrentDay != "" && st.ActiveSec > 0 {
		logs = append(logs, storage.LogEntry{
			Day:           st.CurrentDay,
			SavedAt:       time.Now(),
			DurationMin:   st.ActiveSec / 60.0,
			Bypassed:      st.Status == storage.StatusBypassed,
			AbortAttempts: st.AbortAttempts,
			AbortReason:   st.BypassReason,
		})
	}
	renderReport(cfg, logs)
}

func barColorStyle(mins float64) lipgloss.Style {
	switch {
	case mins >= 180:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	case mins >= 120:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("208"))
	case mins >= 60:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("178"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("71"))
	}
}

func renderReport(cfg *config.Config, logs []storage.LogEntry) {
	dict := i18n.Get(cfg.Language)
	unit := "min"
	if cfg.Language == "ja" {
		unit = "分"
	}

	fmt.Println("\n" + boldStyle.Render(dict.ReportTitle))

	if len(logs) == 0 {
		fmt.Println(dimStyle.Render(dict.NoRecords))
		return
	}

	var totalMin, sevenDayMin float64
	daily := make(map[string]float64)

	now := time.Now().In(cfg.Location())
	todayLogical := config.LogicalDay(now, cfg.ResetTime)
	cutoffTime, _ := time.Parse("2006-01-02", todayLogical)
	cutoff := cutoffTime.AddDate(0, 0, -6).Format("2006-01-02")

	for _, l := range logs {
		day := l.Day
		if day == "" && !l.SavedAt.IsZero() {
			day = l.SavedAt.Format("2006-01-02")
		}
		totalMin += l.DurationMin
		daily[day] += l.DurationMin
		if day >= cutoff {
			sevenDayMin += l.DurationMin
		}
	}

	fmt.Printf(dict.ReportSummaryFmt, sevenDayMin, sevenDayMin/60.0, totalMin)

	days := make([]string, 7)
	dayMins := make([]float64, 7)
	maxDaily := 0.0
	for i := 0; i < 7; i++ {
		d := cutoffTime.AddDate(0, 0, -(6 - i)).Format("2006-01-02")
		days[i] = d
		dayMins[i] = daily[d]
		if daily[d] > maxDaily {
			maxDaily = daily[d]
		}
	}

	scale := 10.0
	if maxDaily > 360 {
		scale = maxDaily / 36.0
	}

	dayBars := make([]int, 7)
	maxBarLen := 10
	for i := 0; i < 7; i++ {
		b := int(dayMins[i] / scale)
		if dayMins[i] > 0 && b == 0 {
			b = 1
		}
		dayBars[i] = b
		if b > maxBarLen {
			maxBarLen = b
		}
	}

	fmt.Println(dimStyle.Render(dict.DailyHeader))
	for i := 0; i < 7; i++ {
		b := dayBars[i]
		barPart := ""
		if b > 0 {
			barPart = barColorStyle(dayMins[i]).Render(strings.Repeat("█", b))
		}
		padding := strings.Repeat(" ", maxBarLen-b)
		fmt.Printf("%s | %s%s  %4.0f %s\n", days[i], barPart, padding, dayMins[i], unit)
	}

	fmt.Println("\n" + dimStyle.Render(dict.RecentHeader))
	start := len(logs) - 8
	if start < 0 {
		start = 0
	}
	for i := len(logs) - 1; i >= start; i-- {
		l := logs[i]
		day := l.Day
		if day == "" && !l.SavedAt.IsZero() {
			day = l.SavedAt.Format("2006-01-02")
		}
		if l.AbortReason != "" {
			fmt.Printf("%s  %5.1f %s  %s\n",
				day, l.DurationMin, unit, dimStyle.Render(l.AbortReason))
		} else {
			fmt.Printf("%s  %5.1f %s\n",
				day, l.DurationMin, unit)
		}
	}
}
