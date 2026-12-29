package i18n

type Dict struct {
	AppTitle             string
	SetupTitle           string
	SettingsTitle        string
	SettingsLockedErr    string
	SettingsRelaxPrompt  string
	SettingsUpdated      string
	EnvFormat            string
	TzInfoFormat         string
	TzModeLabel          string
	TzAutoOptionFmt      string
	DisplayModeLabel     string
	DailyLimitLabel      string
	ResetTimeLabel       string
	ScheduleEnableLabel  string
	BanStartLabel        string
	BanEndLabel          string
	ErrInvalidTime       string
	GUINotifyLabel       string
	NotifyIntervalsLabel string
	NotifyMessageLabel   string
	LockNotifyMsgLabel   string
	ErrInvalidIntervals  string
	DefaultNotifyMsg     string
	DefaultLockNotifyMsg string
	DefaultLockScreenMsg string
	LockMsgLabel         string
	SystemdLabel         string
	InstallDone          string
	ErrInvalidInt        string
	MenuStop             string
	MenuStatus           string
	MenuReport           string
	MenuSettings         string
	MenuQuit             string
	StatusTracking       string
	StatusBypassed       string
	StatusLockedWord     string
	StatusLineWork       string
	StatusLineBypassed   string
	StatusLocked         string
	ScheduleSummaryFmt   string
	NotTrackingMsg       string
	UsedLabel            string
	LimitLabel           string
	RemainingLabel       string
	ResetAtLabel         string
	AbortsLabel          string
	BackHint             string
	EnterHint            string
	RemainingNotifySub   string
	ScheduleNotifyBody   string
	LockStartNotify      string
	ScheduleLockNotify   string
	ExitBlockedTitle     string
	ExitConfirm1         string
	ExitConfirm2         string
	ExitConfirm3         string
	YesLabel             string
	NoLabel              string
	CancelledLabel       string
	ExitTypePrompt       string
	ExitReasonPrompt     string
	MinCharsErr          string
	BrowserOpened        string
	InvalidSpeedReset    string
	ChallengeMismatch    string
	WrongMathErr         string
	ReportTitle          string
	NoRecords            string
	ReportSummaryFmt     string
	DailyHeader          string
	RecentHeader         string
	UninstallTitle       string
	UninstallActiveErr   string
	UninstallRecordedFmt string
	UninstallConfirms    []string
	CooldownWaitFmt      string
	CooldownResetMsg     string
	CooldownCancelHint   string
	SlowSteps            []string
	UninstallDone        string
}

var JA = Dict{
	AppTitle:             "dwyt",
	SetupTitle:           "dwyt 初期設定",
	SettingsTitle:        "dwyt 設定変更",
	SettingsLockedErr:    "ロック中は設定を変更できません",
	SettingsRelaxPrompt:  "制限を緩める変更が含まれています。解除手続きを行ってください:",
	SettingsUpdated:      "設定を更新しました。",
	EnvFormat:            "環境: ディスプレイ=%s デスクトップ=%s",
	TzInfoFormat:         "時刻確認: %s (%s) | ローカル=%s / UTC=%s\n",
	TzModeLabel:          "使用するタイムゾーン",
	TzAutoOptionFmt:      "ローカル自動 (%s / %s)",
	DisplayModeLabel:     "ディスプレイサーバー",
	DailyLimitLabel:      "1日の使用上限時間 (分)",
	ResetTimeLabel:       "1日のリセット時刻 (例: 00:00 / 06:00)",
	ScheduleEnableLabel:  "特定の禁止時間帯 (何時〜何時) を設定する",
	BanStartLabel:        "使用禁止の開始時刻 (例: 23:00)",
	BanEndLabel:          "使用禁止の終了時刻 (例: 06:00)",
	ErrInvalidTime:       "HH:MM 形式で入力してください (例: 00:00)",
	GUINotifyLabel:       "デスクトップ通知を有効にする (XFCE / KDE)",
	NotifyIntervalsLabel: "通知を送るタイミング (残り分数・カンマ区切り)",
	NotifyMessageLabel:   "残り時間通知の文面 ({min}=残り分)",
	LockNotifyMsgLabel:   "ロック発動時の通知文面",
	ErrInvalidIntervals:  "正の整数をカンマ区切りで入力してください (例: 10,5,1)",
	DefaultNotifyMsg:     "本日の残り時間はあと {min} 分です",
	DefaultLockNotifyMsg: "本日の上限時間に達しました。端末をロックします。",
	DefaultLockScreenMsg: "時間になったため、今日は端末を使えません。",
	LockMsgLabel:         "ロック画面の表示テキスト",
	SystemdLabel:         "systemdユーザーサービスに登録する",
	InstallDone:          "セットアップを完了しました。",
	ErrInvalidInt:        "正の整数を入力してください",
	MenuStop:             "本日のみ制限を強制解除",
	MenuStatus:           "ステータス確認",
	MenuReport:           "ログ・レポート",
	MenuSettings:         "設定変更 (上限・時刻・通知)",
	MenuQuit:             "TUIを閉じる (バックグラウンド計測継続)",
	StatusTracking:       "自動計測中",
	StatusBypassed:       "本日解除済み (計測継続)",
	StatusLockedWord:     "ロック中",
	StatusLineWork:       "状態: %s | 使用: %.1f / %d 分 (残り %s)",
	StatusLineBypassed:   "状態: %s | 本日使用: %.1f 分",
	StatusLocked:         "ロック中 | 解除予定: %s (残り %s)\n",
	ScheduleSummaryFmt:   "禁止時間帯: %s〜%s (%s)\n",
	NotTrackingMsg:       "現在制限解除済みまたはロック中です",
	UsedLabel:            "本日使用",
	LimitLabel:           "1日上限",
	RemainingLabel:       "残り時間",
	ResetAtLabel:         "リセット時刻",
	AbortsLabel:          "解除試行",
	BackHint:             "[q] 戻る",
	EnterHint:            "[Enterで戻る]",
	RemainingNotifySub:   "dwyt",
	ScheduleNotifyBody:   "禁止時間帯 (%s) まであと %d 分です。",
	LockStartNotify:      "本日の上限時間に達しました。端末をロックします。",
	ScheduleLockNotify:   "禁止時間帯に入ったため端末をロックします。",
	ExitBlockedTitle:     "制限解除確認",
	ExitConfirm1:         "本日の使用上限を強制解除しますか？",
	ExitConfirm2:         "再確認: 本当に本日の時間制限を解除しますか？",
	ExitConfirm3:         "最終確認: 解除履歴が記録されます。続行しますか？",
	YesLabel:             "はい",
	NoLabel:              "いいえ",
	CancelledLabel:       "キャンセルしました",
	ExitTypePrompt:       "ブラウザに表示された文字列を手入力してください:",
	ExitReasonPrompt:     "解除理由を入力してください (15文字以上):",
	MinCharsErr:          "15文字以上で入力してください",
	BrowserOpened:        "ブラウザで確認用ページを開きました: ",
	InvalidSpeedReset:    "不自然な入力速度を検知しました。画像を再生成したのでブラウザを更新してください。",
	ChallengeMismatch:    "文字列が一致しません。ブラウザを確認してやり直してください。",
	WrongMathErr:         "計算結果が正しくありません",
	ReportTitle:          "ログレポート",
	NoRecords:            "記録がありません",
	ReportSummaryFmt:     "直近7日: %.1f 分 (%.2f 時間) | 累計: %.1f 分\n\n",
	DailyHeader:          "[直近7日間]",
	RecentHeader:         "[日別履歴]",
	UninstallTitle:       "dwyt アンインストール",
	UninstallActiveErr:   "ロック中はアンインストールできません",
	UninstallRecordedFmt: "記録データ: %d 日分 (累計 %.1f 分)\n",
	UninstallConfirms: []string{
		"ほんとにいいんですか？",
		"ほんとにいいんですね？",
		"ほんとのほんとですか？",
		"記録された作業ログもすべて削除されます。後悔しませんか？",
		"最後の確認です。本当にアンインストールを実行しますか？",
	},
	CooldownWaitFmt:    "待機中: キーボードに触れず %d 秒待ってください",
	CooldownResetMsg:   "入力を検知したためタイマーを 60 秒にリセットしました",
	CooldownCancelHint: "[q] アンインストールを中止",
	SlowSteps: []string{
		"監視デーモンを切り離しています...",
		"systemd 保護設定を解除しています...",
		"dwyt.service を停止しています...",
		"実行バイナリを削除しています...",
		"履歴ログを消去しています...",
		"設定ファイルを削除しています...",
		"最終処理を実行しています...",
	},
	UninstallDone: "dwyt をアンインストールしました。",
}

var EN = Dict{
	AppTitle:             "dwyt",
	SetupTitle:           "dwyt setup",
	SettingsTitle:        "dwyt settings",
	SettingsLockedErr:    "cannot change settings while locked",
	SettingsRelaxPrompt:  "Relaxing restrictions requires verification:",
	SettingsUpdated:      "Settings updated.",
	EnvFormat:            "env: display=%s desktop=%s",
	TzInfoFormat:         "time: %s (%s) | local=%s / UTC=%s\n",
	TzModeLabel:          "Timezone",
	TzAutoOptionFmt:      "Local auto (%s / %s)",
	DisplayModeLabel:     "Display server",
	DailyLimitLabel:      "Daily usage limit (minutes)",
	ResetTimeLabel:       "Daily reset time (e.g. 00:00 / 06:00)",
	ScheduleEnableLabel:  "Enable restricted time window (ban hours)",
	BanStartLabel:        "Ban start time (e.g. 23:00)",
	BanEndLabel:          "Ban end time (e.g. 06:00)",
	ErrInvalidTime:       "enter in HH:MM format (e.g. 00:00)",
	GUINotifyLabel:       "Enable desktop notifications (XFCE / KDE)",
	NotifyIntervalsLabel: "Notification intervals (minutes before end, comma-separated)",
	NotifyMessageLabel:   "Notification text ({min}=remaining min)",
	LockNotifyMsgLabel:   "Notification text when lock engages",
	ErrInvalidIntervals:  "enter positive integers separated by commas (e.g. 10,5,1)",
	DefaultNotifyMsg:     "{min} min remaining today",
	DefaultLockNotifyMsg: "Daily limit reached. Locking terminal.",
	DefaultLockScreenMsg: "Time limit reached. Terminal is unavailable today.",
	LockMsgLabel:         "Lock screen message",
	SystemdLabel:         "Enable systemd --user service",
	InstallDone:          "Setup complete.",
	ErrInvalidInt:        "please enter a positive integer",
	MenuStop:             "Bypass limit for today",
	MenuStatus:           "Status",
	MenuReport:           "Report",
	MenuSettings:         "Settings (limit / schedule / notify)",
	MenuQuit:             "Exit TUI (Daemon keeps tracking)",
	StatusTracking:       "TRACKING",
	StatusBypassed:       "BYPASSED TODAY",
	StatusLockedWord:     "LOCKED",
	StatusLineWork:       "status: %s | used: %.1f / %d min (rem %s)",
	StatusLineBypassed:   "status: %s | used today: %.1f min",
	StatusLocked:         "LOCKED | unlocks at: %s (rem %s)\n",
	ScheduleSummaryFmt:   "ban window: %s-%s (%s)\n",
	NotTrackingMsg:       "limit is already bypassed or locked",
	UsedLabel:            "used today",
	LimitLabel:           "daily limit",
	RemainingLabel:       "remaining",
	ResetAtLabel:         "resets at",
	AbortsLabel:          "attempts",
	BackHint:             "[q] back",
	EnterHint:            "[Enter]",
	RemainingNotifySub:   "dwyt",
	ScheduleNotifyBody:   "Restricted window (%s) begins in %d min.",
	LockStartNotify:      "Daily limit reached. Locking terminal.",
	ScheduleLockNotify:   "Restricted time window reached. Locking terminal.",
	ExitBlockedTitle:     "Bypass Verification",
	ExitConfirm1:         "Bypass today's daily limit?",
	ExitConfirm2:         "Confirm again: bypass today's time restriction?",
	ExitConfirm3:         "Final check: this will be logged. Proceed?",
	YesLabel:             "Yes",
	NoLabel:              "No",
	CancelledLabel:       "cancelled",
	ExitTypePrompt:       "Type the string shown in your browser:",
	ExitReasonPrompt:     "Reason for bypass (min 15 chars):",
	MinCharsErr:          "min 15 chars required",
	BrowserOpened:        "opened in browser: ",
	InvalidSpeedReset:    "invalid input speed detected. code regenerated — reload browser tab.",
	ChallengeMismatch:    "mismatch. check the browser tab and try again.",
	WrongMathErr:         "wrong answer",
	ReportTitle:          "Log Report",
	NoRecords:            "no records",
	ReportSummaryFmt:     "7d: %.1f min (%.2f h) | all: %.1f min\n\n",
	DailyHeader:          "[last 7 days]",
	RecentHeader:         "[daily history]",
	UninstallTitle:       "dwyt uninstall",
	UninstallActiveErr:   "cannot uninstall while locked",
	UninstallRecordedFmt: "recorded data: %d days (%.1f min total)\n",
	UninstallConfirms: []string{
		"Are you sure you want to uninstall dwyt?",
		"Are you really sure?",
		"Really, really sure?",
		"All logged work history will be permanently lost. No regrets?",
		"Final confirmation: proceed with uninstallation?",
	},
	CooldownWaitFmt:    "cooldown: wait %ds without touching keyboard",
	CooldownResetMsg:   "input detected: timer reset to 60s",
	CooldownCancelHint: "[q] cancel uninstall",
	SlowSteps: []string{
		"detaching daemon watcher...",
		"revoking systemd unit protection...",
		"stopping dwyt.service...",
		"removing binary files...",
		"purging history logs...",
		"cleaning configuration...",
		"finalizing...",
	},
	UninstallDone: "dwyt uninstalled.",
}

func Get(lang string) Dict {
	if lang == "en" {
		return EN
	}
	return JA
}
