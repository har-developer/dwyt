[English](./README_en.md) | 日本語

# dwyt

**Don't waste your time.**  
Arch Linux（X11 / Wayland・XFCE / KDE）向けの自動時間計測・強制ロックCLIです。

PCの稼働時間をバックグラウンドで自動計測し、1日の使用上限時間または指定した禁止時間帯に達すると端末をロックします。

## インストール方法

1. 必要なパッケージをインストールします。

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel
```

2. リポジトリをクローンしてフォルダへ移動します。

```bash
git clone https://github.com/har-developer/dwyt.git
cd dwyt
```

3. ビルド・配置し、初期セットアップを実行します。

```bash
sudo make install-bin
dwyt install
```

## 起動方法・使い方

### 初回セットアップについて

`dwyt install`（または設定ファイルがない状態で `dwyt`）を実行すると、セットアップ画面が表示されます。  
1項目ずつ案内が表示されるので、言語・ディスプレイサーバー・1日の上限時間・禁止時間帯・通知などを設定してください。完了すると `systemd` ユーザーサービスへ登録され、裏で自動計測が始まります。

### 基本コマンド

ターミナルから以下のコマンドを実行します。

```bash
dwyt              # TUIメニューを起動
dwyt status       # 本日の使用時間・残り時間・禁止時間帯を表示
dwyt report       # 過去7日間の使用ログ・グラフを表示
dwyt settings     # 1日の上限時間・禁止時間帯・通知文面などを変更
dwyt stop         # 本日のみ上限を強制解除（解除手続きが必要です）
dwyt uninstall    # アンインストール（解除手続きが必要です）
```

## ヘルプ

**"ビルドができない・ロック画面の文字が化ける場合（必要なパッケージについて）"**

環境によっては以下のパッケージが必要になります。

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel noto-fonts-cjk
```

**"制限解除やアンインストールについて"**

* `dwyt` は衝動的な解除を防ぐため、稼働中に制限を緩める操作（`dwyt stop` / `dwyt settings` での上限引き上げ / `dwyt uninstall`）を行う際に、ブラウザで開くコピー不可画像の文字入力や待機時間などの確認手続きが必要になります。
* ロック画面発動中は、設定された解除時刻（翌日のリセット時刻または禁止時間帯の終了時刻）になるまで解除できません。
