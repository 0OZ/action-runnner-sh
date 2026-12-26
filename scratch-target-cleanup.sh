#!/usr/bin/env bash
# Remove Cargo target dirs that finished Claude sessions left in their scratch space.
# rust-target-cleanup.sh does not look that deep into ~/.cache, so they pile up
# (100 GB on 2026-12-25). A dir goes only when all of these hold:
#   1. Cargo made it (CACHEDIR.TAG and .rustc_info.json are present)
#   2. nothing in it changed for MIN_AGE_H hours
#   3. no process or running container uses its session folder
#   4. no open Claude session mentions that session folder
# If a check cannot run, nothing is removed.
# Cron: 30 3,15 * * *   DRY_RUN=1 lists what would go and removes nothing.
set -uo pipefail

DOCKER="${DOCKER:-/usr/bin/docker}"
ROOT="${SCRATCH_ROOT:-/home/christian/.cache/claude/tmp/claude-1001}"
CLAUDE_DIR="${CLAUDE_DIR:-/home/christian/.claude}"
LOG="${LOG:-/home/christian/actions-runner/scratch-target-cleanup.log}"
LOCK="${LOCK:-/tmp/scratch-target-cleanup.lock}"
MIN_AGE_H="${MIN_AGE_H:-12}"
DRY_RUN="${DRY_RUN:-0}"

exec 9>"$LOCK"
flock -n 9 || exit 0

avail_gb() { df --output=avail -BG / | tail -1 | tr -dc '0-9'; }

abort() {
  echo "$(date -Is)  aborted, nothing removed: $1" >&2
  exit 1
}

# <root>/s/<id>/scratchpad/target -> <root>/s/<id>
session_dir() {
  local rel=${1#"$ROOT"/} group
  group=${rel%%/*}
  rel=${rel#*/}
  printf '%s/%s/%s\n' "$ROOT" "$group" "${rel%%/*}"
}

cargo_targets() {
  find "$ROOT" -mindepth 3 -maxdepth 9 \( -name node_modules -o -name .git \) -prune -o \
    -type d -name '*target*' -exec test -f '{}/CACHEDIR.TAG' \; \
    -exec test -f '{}/.rustc_info.json' \; -print0 -prune
}

# prints every scratch path named by a process or mounted in a running container
paths_in_use() {
  local mounts
  mounts=$($DOCKER ps --no-trunc --format '{{.Mounts}}') || return 1
  tr ',' '\n' <<<"$mounts"
  cat /proc/[0-9]*/{cmdline,environ,maps} 2>/dev/null | tr '\0' '\n' | grep -aF "$ROOT/"
  find /proc/[0-9]*/{cwd,exe,fd} -maxdepth 1 -lname "$ROOT/*" -printf '%l\n' 2>/dev/null
  return 0
}

# prints the transcript file and subagent dir of every open session
open_transcripts() {
  local f pid sid
  [ -d "$CLAUDE_DIR/sessions" ] && [ -d "$CLAUDE_DIR/projects" ] || return 1
  for f in "$CLAUDE_DIR"/sessions/*.json; do
    pid=$(basename "$f" .json)
    [ -d "/proc/$pid" ] || continue
    sid=$(jq -er '.sessionId' "$f") || return 1
    find "$CLAUDE_DIR/projects" -mindepth 2 -maxdepth 2 \( -name "$sid.jsonl" -o -name "$sid" \)
  done
}

# grep exits 1 only for a clean "no match"; an unreadable transcript counts as a mention
mentioned() {
  [ "${#transcripts[@]}" -gt 0 ] || return 1
  grep -rqF -e "$1" -- "${transcripts[@]}"
  [ $? -ne 1 ]
}

[ -d "$ROOT" ] || abort "$ROOT is missing"
before=$(avail_gb)

stale=()
transcripts=()
while IFS= read -r -d '' target; do
  if [ -n "$(find "$target" -mmin "-$((MIN_AGE_H * 60))" -print -quit)" ]; then
    echo "keep (changed in the last ${MIN_AGE_H}h): $target"
  else
    stale+=("$target")
  fi
done < <(cargo_targets)

removed=0
removed_mb=0
if [ "${#stale[@]}" -gt 0 ]; then
  # taken after the slow age scan so the gap before rm stays short
  listed=$(open_transcripts) || abort "cannot read the open Claude sessions"
  [ -z "$listed" ] || mapfile -t transcripts <<<"$listed"
  used=$(paths_in_use) || abort "docker does not answer"
fi

for target in "${stale[@]}"; do
  session=$(session_dir "$target")
  if grep -qF -e "$session" <<<"$used"; then
    echo "keep (in use): $target"
    continue
  fi
  if mentioned "$(basename "$session")"; then
    echo "keep (open session): $target"
    continue
  fi
  mb=$(du -s -B1M "$target" | cut -f1)
  if [ "$DRY_RUN" = 1 ]; then
    echo "would remove ${mb} MB: $target"
  elif rm -rf -- "$target"; then
    echo "removed ${mb} MB: $target"
  else
    echo "failed to remove: $target" >&2
    continue
  fi
  removed=$((removed + 1))
  removed_mb=$((removed_mb + mb))
done

if [ "$DRY_RUN" = 1 ]; then
  echo "dry run: would remove $removed dirs, $((removed_mb / 1024)) GB"
  exit 0
fi
printf '%s  targets=%d (%d GB)  free %sG -> %sG\n' \
  "$(date -Is)" "$removed" "$((removed_mb / 1024))" "$before" "$(avail_gb)" >> "$LOG"
