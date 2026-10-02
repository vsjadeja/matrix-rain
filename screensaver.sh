#!/usr/bin/env bash
# Idle watcher: starts matrix-rain as a screensaver after the desktop has been idle.
# Usage: screensaver.sh [idle-minutes]   (default 10)
# It won't start while something inhibits idle, e.g. a playing video.
dir="$(cd "$(dirname "$0")" && pwd)"
timeout_ms=$(( ${1:-10} * 60 * 1000 ))

idle_ms() {
	gdbus call --session --dest org.gnome.Mutter.IdleMonitor \
		--object-path /org/gnome/Mutter/IdleMonitor/Core \
		--method org.gnome.Mutter.IdleMonitor.GetIdletime | sed 's/.*uint64 \([0-9]*\).*/\1/'
}

idle_inhibited() {
	# Flag 8 = idle inhibit (video players, presentations, etc.)
	gdbus call --session --dest org.gnome.SessionManager \
		--object-path /org/gnome/SessionManager \
		--method org.gnome.SessionManager.IsInhibited 8 | grep -q true
}

while true; do
	if ! pgrep -x matrix-rain >/dev/null &&
		[ "$(idle_ms)" -ge "$timeout_ms" ] && ! idle_inhibited; then
		"$dir/matrix-rain" -screensaver
	fi
	sleep 5
done
