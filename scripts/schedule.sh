#!/bin/sh
# Writes or removes the launchd agent of an unattended gh-sweep run on a Mac.
# make schedule and make unschedule run it on the host, because the image
# cannot reach launchd. The agent calls the installed launcher, which runs
# the image. Usage:
#   SCHEDULE_ARGS="--clean-artifacts --mine --older-than 5" \
#     SCHEDULE_TIME=03:00 sh scripts/schedule.sh install
#   sh scripts/schedule.sh remove
# The values come from the variables below, so each one is configurable.
set -eu

name=gh-sweep
label="${SCHEDULE_LABEL:-com.user.gh-sweep}"
prefix="${PREFIX:-$HOME/.local}"
launcher="$prefix/bin/$name"
log_dir="${SCHEDULE_LOG_DIR:-$HOME/Library/Logs/$name}"
agent_dir="$HOME/Library/LaunchAgents"
plist="$agent_dir/$label.plist"

# The write flags that delete or archive. An unattended run needs one of
# them. The test of internal/cli keeps this list equal to sweep.All.
write_flags="delete-runs delete-run-logs delete-caches delete-releases delete-release-assets delete-package-versions delete-codespaces delete-merged-branches delete-deployments delete-unused-environments archive clean-all clean-artifacts clean-images"

die() {
  printf '%s\n' "$name schedule: $1" >&2
  exit 1
}

# Succeeds when one word names a write flag, as -flag or --flag.
has_write_flag() {
  for word in "$@"; do
    flag="${word#-}"
    flag="${flag#-}"
    flag="${flag%%=*}"
    case "$word" in
    -*) ;;
    *) continue ;;
    esac
    case " $write_flags " in
    *" $flag "*) return 0 ;;
    esac
  done
  return 1
}

# Succeeds when the words name the repositories: --mine, --org, --user,
# --repo, or an owner/name word.
has_scope() {
  for word in "$@"; do
    case "$word" in
    -mine | --mine | -org | --org | -user | --user | -repo | --repo) return 0 ;;
    -*) ;;
    */*) return 0 ;;
    esac
  done
  return 1
}

# Prints the hour and the minute of HH:MM as two numbers, or fails.
parse_time() {
  case "$1" in
  [0-9][0-9]:[0-9][0-9]) ;;
  *) return 1 ;;
  esac
  hour="${1%%:*}"
  minute="${1##*:}"
  hour="${hour#0}"
  minute="${minute#0}"
  hour="${hour:-0}"
  minute="${minute:-0}"
  [ "$hour" -le 23 ] && [ "$minute" -le 59 ] || return 1
  printf '%s %s' "$hour" "$minute"
}

xml() {
  printf '%s' "$1" | sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g'
}

# The PATH of the agent. launchd starts with a short PATH, so the agent
# names the folder of the podman that runs now, and the usual folders.
launchd_path() {
  podman_dir="$(dirname "$(command -v podman)")"
  path="$HOME/.local/bin:/opt/podman/bin:/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
  case ":$path:" in
  *":$podman_dir:"*) ;;
  *) path="$podman_dir:$path" ;;
  esac
  printf '%s' "$path"
}

# Prints the plist. The arguments are the words of SCHEDULE_ARGS.
write_plist() {
  printf '%s\n' '<?xml version="1.0" encoding="UTF-8"?>' \
    '<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">' \
    '<plist version="1.0">' '<dict>' \
    "  <key>Label</key><string>$(xml "$label")</string>" \
    '  <key>ProgramArguments</key>' '  <array>' \
    "    <string>$(xml "$launcher")</string>"
  for word in "$@"; do
    printf '%s\n' "    <string>$(xml "$word")</string>"
  done
  printf '%s\n' '  </array>' \
    '  <key>StartCalendarInterval</key>' \
    "  <dict><key>Hour</key><integer>$hour</integer><key>Minute</key><integer>$minute</integer></dict>" \
    '  <key>RunAtLoad</key><false/>' \
    "  <key>StandardOutPath</key><string>$(xml "$log_dir")/launchd.out.log</string>" \
    "  <key>StandardErrorPath</key><string>$(xml "$log_dir")/launchd.err.log</string>" \
    '  <key>EnvironmentVariables</key>' \
    "  <dict><key>PATH</key><string>$(xml "$(launchd_path)")</string></dict>" \
    '</dict>' '</plist>'
}

install_agent() {
  [ "$(uname -s)" = Darwin ] || die "launchd exists only on macOS, and this host is $(uname -s). Nothing was written."
  [ -n "${SCHEDULE_ARGS:-}" ] || die "set ARGS to the flags of the run, for example ARGS=\"--clean-artifacts --mine --older-than 5\"."
  set -f
  # shellcheck disable=SC2086
  set -- $SCHEDULE_ARGS
  set +f
  has_write_flag "$@" || die "ARGS has no write flag or clean shortcut. A scheduled run has no terminal, so it cannot open the checklist."
  has_scope "$@" || die "ARGS names no repository. Pass owner/name, --mine, --org NAME, or --user NAME."
  times="$(parse_time "${SCHEDULE_TIME:-03:00}")" || die "TIME must be HH:MM from 00:00 to 23:59, not ${SCHEDULE_TIME:-}."
  hour="${times% *}"
  minute="${times#* }"
  [ -x "$launcher" ] || die "the launcher $launcher is missing. Run make install first."
  command -v podman >/dev/null 2>&1 || die "podman is not installed or not in PATH."
  mkdir -p "$agent_dir" "$log_dir"
  write_plist "$@" >"$plist.tmp"
  mv "$plist.tmp" "$plist"
  uid="$(id -u)"
  launchctl bootout "gui/$uid/$label" 2>/dev/null || true
  launchctl bootstrap "gui/$uid" "$plist" || die "launchctl bootstrap failed. The agent file stays at $plist."
  printf '%s\n' "$name schedule: $label runs '$name $*' every day at $(printf '%02d:%02d' "$hour" "$minute")." \
    "plist: $plist" "logs: $log_dir"
}

remove_agent() {
  [ "$(uname -s)" = Darwin ] || die "launchd exists only on macOS, and this host is $(uname -s). Nothing was removed."
  launchctl bootout "gui/$(id -u)/$label" 2>/dev/null || true
  if [ -f "$plist" ]; then
    rm -f "$plist"
    printf '%s\n' "$name schedule: removed $label."
  else
    printf '%s\n' "$name schedule: no agent $label was installed."
  fi
}

case "${1:-}" in
install) install_agent ;;
remove) remove_agent ;;
*) die "usage: schedule.sh install | remove" ;;
esac
