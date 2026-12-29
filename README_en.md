English | [日本語](./README.md)

# dwyt

**Don't waste your time.**  
An automatic time-tracking and mandatory screen-lock CLI for Arch Linux (X11 / Wayland, XFCE / KDE).

It automatically tracks your PC usage in the background and locks your terminal once you reach your daily limit or enter a restricted time window.

## Installation

### From Releases

1. Open **Releases** on the right side of this page.
2. Download and extract the archive for the version you want to use.
3. Open a terminal and navigate to the extracted folder.
   (See **Help** below if you are unsure how to change directories.)
4. Run the following commands in order to install the binary and run initial setup:

```bash
chmod +x dwyt
sudo install -Dm755 dwyt /usr/local/bin/dwyt
dwyt install
```

### Build from Source

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel
git clone https://github.com/<your-username>/dwyt.git
cd dwyt
sudo make install-bin
dwyt install
```

## Usage

### Initial Setup

Running `dwyt install` (or launching `dwyt` for the first time) starts the setup wizard.  
Follow the one-step-at-a-time prompts to configure language, display server, daily limit, restricted hours, and notifications. Once completed, `dwyt` registers a `systemd --user` service and begins tracking automatically.

### Commands

Run any of the following commands in your terminal:

```bash
dwyt              # Launch TUI menu
dwyt status       # Show today's usage, remaining time, and ban window
dwyt report       # Show 7-day usage log and bar chart
dwyt settings     # Modify daily limit, schedule, notifications, etc.
dwyt stop         # Bypass today's limit (verification required)
dwyt uninstall    # Uninstall dwyt (verification required)
```

## Help

**"How to navigate to the folder in terminal"**

1. Rename the extracted folder to `dwyt` and move it into your home directory.
2. Run the following command in your terminal:

```bash
cd ~/dwyt
```

**"Build/launch fails or lock screen characters look broken (Required packages)"**

Depending on your environment, install the following packages:

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel noto-fonts-cjk
```

**"About bypassing restrictions & uninstalling"**

* To prevent impulsive overrides, relaxing limits (`dwyt stop`, raising limits in `dwyt settings`, or `dwyt uninstall`) requires completing a verification flow, including typing a non-copyable challenge image opened in your browser.
* While the lock screen is active, it cannot be dismissed until the scheduled reset time or the end of the restricted window.

##### Check the Releases page on GitHub for the latest version.
