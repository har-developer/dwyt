English | [日本語](./README.md)

# dwyt

**Don't waste your time.**  
An automatic time-tracking and mandatory screen-lock CLI for Arch Linux (X11 / Wayland, XFCE / KDE).

It automatically tracks your PC usage in the background and locks your terminal once you reach your daily limit or enter a restricted time window.

## Installation

1. Install the required packages.

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel
```

2. Clone the repository and move into the directory.

```bash
git clone https://github.com/<your-username>/dwyt.git
cd dwyt
```

3. Build, install the binary, and run initial setup.

```bash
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

**"Build fails or lock screen characters look broken (Required packages)"**

Depending on your environment, install the following packages:

```bash
sudo pacman -S --needed go wayland wayland-protocols base-devel noto-fonts-cjk
```

**"About bypassing restrictions & uninstalling"**

* To prevent impulsive overrides, relaxing limits (`dwyt stop`, raising limits in `dwyt settings`, or `dwyt uninstall`) requires completing a verification flow, including typing a non-copyable challenge image opened in your browser.
* While the lock screen is active, it cannot be dismissed until the scheduled reset time or the end of the restricted window.
