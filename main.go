package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"dwyt/internal/config"
	"dwyt/internal/daemon"
	"dwyt/internal/installer"
	"dwyt/internal/locker"
	"dwyt/internal/storage"
	"dwyt/internal/tui"
)

func main() {
	if len(os.Args) > 1 {
		cfg, _ := config.Load()

		switch os.Args[1] {
		case "-h", "--help", "help":
			printHelp()
			return

		case "status":
			tui.PrintStatus(cfg)
			return

		case "report":
			tui.PrintReport(cfg)
			return

		case "settings":
			if err := installer.Settings(); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return

		case "stop":
			tui.StopDirect(cfg)
			return

		case "install":
			if err := installer.Run(); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return

		case "uninstall":
			if err := installer.Uninstall(); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return

		case "daemon":
			daemon.Run()
			return

		case "lock":
			signal.Ignore(syscall.SIGINT, syscall.SIGTERM)
			st, err := storage.LoadState()
			if err != nil || st.Status != storage.StatusLocked {
				return
			}
			total := st.LockEndAt.Sub(time.Now())
			if total <= 0 {
				return
			}
			if err := locker.EngageLock(cfg, st.LockEndAt, total); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		}
	}

	if _, err := os.Stat(config.ConfigPath()); os.IsNotExist(err) {
		if err := installer.Run(); err != nil {
			os.Exit(1)
		}
	}
	tui.Run()
}

func printHelp() {
	fmt.Print(`dwyt - Don't waste your time.

usage:
  dwyt                  launch TUI
  dwyt status           show current usage & remaining time
  dwyt report           show usage log report
  dwyt settings         modify daily limit / schedule / notifications
  dwyt stop             bypass today's limit (verification required)
  dwyt install          run setup & enable systemd daemon
  dwyt uninstall        remove dwyt (verification required)
`)
}
