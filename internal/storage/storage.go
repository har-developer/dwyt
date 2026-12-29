package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"dwyt/internal/config"
)

type Status string

const (
	StatusTracking Status = "tracking"
	StatusLocked   Status = "locked"
	StatusBypassed Status = "bypassed"
)

type State struct {
	Status          Status    `json:"status"`
	CurrentDay      string    `json:"current_day"`
	ActiveSec       float64   `json:"active_sec"`
	LastTick        time.Time `json:"last_tick"`
	LockEndAt       time.Time `json:"lock_end_at"`
	AbortAttempts   int       `json:"abort_attempts"`
	LastNotifiedMin int       `json:"last_notified_min"`
	BypassReason    string    `json:"bypass_reason,omitempty"`
}

type LogEntry struct {
	Day           string    `json:"day"`
	SavedAt       time.Time `json:"saved_at"`
	DurationMin   float64   `json:"duration_min"`
	Bypassed      bool      `json:"bypassed"`
	AbortAttempts int       `json:"abort_attempts"`
	AbortReason   string    `json:"abort_reason,omitempty"`
}

func StatePath() string {
	return filepath.Join(config.DataDir(), "state.json")
}

func LogPath() string {
	return filepath.Join(config.DataDir(), "history.jsonl")
}

func lockFilePath() string {
	return filepath.Join(config.DataDir(), "dwyt.lock")
}

func withFileLock(fn func() error) error {
	f, err := os.OpenFile(lockFilePath(), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	return fn()
}

func loadStateUnsafe() (*State, error) {
	b, err := os.ReadFile(StatePath())
	if err != nil {
		if os.IsNotExist(err) {
			return &State{Status: StatusTracking, LastNotifiedMin: -1}, nil
		}
		return nil, err
	}
	var st State
	if err := json.Unmarshal(b, &st); err != nil {
		return &State{Status: StatusTracking, LastNotifiedMin: -1}, nil
	}
	return &st, nil
}

func saveStateUnsafe(st *State) error {
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := StatePath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, StatePath())
}

func LoadState() (*State, error) {
	var st *State
	err := withFileLock(func() error {
		var e error
		st, e = loadStateUnsafe()
		return e
	})
	return st, err
}

func SaveState(st *State) error {
	return withFileLock(func() error {
		return saveStateUnsafe(st)
	})
}

func UpdateState(fn func(st *State) error) error {
	return withFileLock(func() error {
		st, err := loadStateUnsafe()
		if err != nil {
			return err
		}
		if err := fn(st); err != nil {
			return err
		}
		return saveStateUnsafe(st)
	})
}

func AppendLog(entry LogEntry) error {
	return withFileLock(func() error {
		f, err := os.OpenFile(LogPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		defer f.Close()
		b, err := json.Marshal(entry)
		if err != nil {
			return err
		}
		_, err = f.Write(append(b, '\n'))
		return err
	})
}

func ReadLogs() ([]LogEntry, error) {
	var logs []LogEntry
	err := withFileLock(func() error {
		f, err := os.Open(LogPath())
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		defer f.Close()

		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var e LogEntry
			if err := json.Unmarshal(sc.Bytes(), &e); err == nil {
				logs = append(logs, e)
			}
		}
		return sc.Err()
	})
	return logs, err
}
