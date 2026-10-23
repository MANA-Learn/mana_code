#!/bin/bash
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
# macOS Bash 3.2 compatible; no model requests or developer SDK required.
set -euo pipefail
export LC_ALL=C

if [ "$(uname -s)" != Darwin ]; then
  printf 'Run this script from Terminal in a logged-in macOS desktop session.\n' >&2
  exit 2
fi
if [ "$#" -gt 1 ]; then
  printf 'Usage: bash test-macos.sh [complete-distribution-directory]\n' >&2
  exit 2
fi
script_dir=$(CDPATH= cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
app_dir=$(CDPATH= cd "${1:-$script_dir}" && pwd)
exe="$app_dir/mana"
library="$app_dir/libghostty-vt.dylib"
layout=flat
if [ ! -r "$exe" ] && [ -d "$app_dir/MANA Code.app/Contents" ]; then
  exe="$app_dir/MANA Code.app/Contents/MacOS/mana"
  library="$app_dir/MANA Code.app/Contents/Resources/libghostty-vt.dylib"
  layout=bundle
fi
for tool in git file shasum sw_vers mktemp; do
  if ! command -v "$tool" >/dev/null 2>&1; then
    printf 'Required system command missing: %s\n' "$tool" >&2
    exit 2
  fi
done
if [ ! -r "$exe" ] || [ ! -r "$library" ] || [ ! -r "$app_dir/SHA256SUMS" ]; then
  printf 'Keep the complete distribution (mana or MANA Code.app), SHA256SUMS and licenses together.\n' >&2
  exit 2
fi
machine=$(uname -m)
binary_info=$(file -b "$exe")
case "$machine:$binary_info" in
  x86_64:*x86_64*|arm64:*arm64*) ;;
  *) printf 'Package does not match this Mac (%s): %s\n' "$machine" "$binary_info" >&2; exit 2 ;;
esac
(cd "$app_dir" && shasum -a 256 -c SHA256SUMS)
git --version
chmod u+x "$exe"

run_dir=$(mktemp -d "${TMPDIR:-/tmp}/mana-code-smoke.XXXXXX")
report="$run_dir/native-smoke.json"
{
  printf 'macOS=%s\narchitecture=%s\nbinary=%s\nlayout=%s\n' "$(sw_vers -productVersion)" "$machine" "$binary_info" "$layout"
  shasum -a 256 "$exe" "$library"
  git --version
} > "$run_dir/environment.txt"
printf '\nReport directory: %s\n' "$run_dir"

show_failure() {
  if [ -r "$report" ]; then
    printf '\nNative smoke report:\n'
    cat "$report"
    printf '\n'
  fi
  printf '\nEnvironment:\n'
  cat "$run_dir/environment.txt"
  printf '\nRecent stderr:\n'
  tail -n 80 "$run_dir/stderr.log" 2>/dev/null || true
}

pid=''
stop_owned() {
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    kill "$pid" 2>/dev/null || true
    wait "$pid" 2>/dev/null || true
  fi
}
trap stop_owned EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
cd "$run_dir"
"$exe" --state "$run_dir/state" --smoke-report "$report" > "$run_dir/stdout.log" 2> "$run_dir/stderr.log" &
pid=$!
elapsed=0
while kill -0 "$pid" 2>/dev/null; do
  if [ "$elapsed" -ge 240 ]; then
    printf 'Native smoke exceeded 240 seconds. Logs retained in %s\n' "$run_dir" >&2
    show_failure
    exit 1
  fi
  sleep 1
  elapsed=$((elapsed + 1))
done
status=0
wait "$pid" || status=$?
pid=''
if [ "$status" -ne 0 ] || [ ! -r "$report" ]; then
  printf 'Native process exit=%s; inspect %s/stderr.log and any report.\n' "$status" "$run_dir" >&2
  show_failure
  exit 1
fi
for key in passed source_preserved auto_refresh_while_running background_auto_refresh real_bell_and_notify hunk_stage_unstage_revert hunk_revert_undo native_multiwindow_lifecycle attention_requires_explicit_handling; do
  if ! grep -Eq "^[[:space:]]*\"$key\"[[:space:]]*:[[:space:]]*true[,]?[[:space:]]*$" "$report"; then
    printf 'Missing successful check: %s. Report retained: %s\n' "$key" "$report" >&2
    show_failure
    exit 1
  fi
done
if ! grep -Eq '^[[:space:]]*"ghostty_terminals"[[:space:]]*:[[:space:]]*2[,]?[[:space:]]*$' "$report"; then
  printf 'Two native terminals were not confirmed. Report: %s\n' "$report" >&2
  show_failure
  exit 1
fi
cat "$report"
printf '\nNative macOS smoke PASS. Reports: %s\n' "$run_dir"
printf 'Menu, IME, screenshot paste and visual interaction still require the accompanying manual checklist.\n'
