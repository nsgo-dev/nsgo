#!/bin/bash
# Narrows what a job builds to what a change can affect, from changes.sh's answers in NSGO_CHANGES_APPLE, _WINDOWS, _ANDROID, _WEB and _LINUX: 'false' leaves that platform out, and anything else, empty included, keeps it.
#
#	scoped.sh targets [-also PLATFORM] T1,T2,...
#		prints the nsgo targets among T1,T2,... that the change can affect, or every one of them when it can affect PLATFORM
#	scoped.sh matrix
#		prints NSGO_FULL_MATRIX: 1 when the change can affect every platform, else the GOOS it can affect, with tags and modules
set -euo pipefail

affects() {
	local v=
	case "$1" in
	apple) v=${NSGO_CHANGES_APPLE:-} ;;
	windows) v=${NSGO_CHANGES_WINDOWS:-} ;;
	android) v=${NSGO_CHANGES_ANDROID:-} ;;
	web) v=${NSGO_CHANGES_WEB:-} ;;
	linux) v=${NSGO_CHANGES_LINUX:-} ;;
	esac
	[ "$v" != false ]
}

platform() {
	case "$1" in
	macos* | tui_macos* | ios* | tvos* | watchos*) echo apple ;;
	windows* | tui_windows*) echo windows ;;
	linux* | tui_linux*) echo linux ;;
	android*) echo android ;;
	web | harmonyos | miniprogram* | minigame*) echo web ;;
	# A target this does not know is kept.
	*) echo "" ;;
	esac
}

case "${1:-}" in
targets)
	shift
	also=
	if [ "${1:-}" = -also ]; then
		also=$2
		shift 2
	fi
	kept=()
	IFS=, read -ra all <<<"${1:-}"
	for t in "${all[@]}"; do
		p=$(platform "$t")
		if [ -z "$p" ] || affects "$p" || { [ -n "$also" ] && affects "$also"; }; then
			kept+=("$t")
		fi
	done
	(IFS=,; echo "${kept[*]-}")
	;;
matrix)
	if affects apple && affects windows && affects android && affects web && affects linux; then
		echo 1
		exit 0
	fi
	entries=()
	affects apple && entries+=(darwin ios)
	affects windows && entries+=(windows)
	affects android && entries+=(android)
	affects web && entries+=(js)
	affects linux && entries+=(linux)
	entries+=(tags modules)
	(IFS=,; echo "${entries[*]}")
	;;
*)
	echo "usage: scoped.sh targets [-also PLATFORM] T1,T2,... | scoped.sh matrix" >&2
	exit 2
	;;
esac
