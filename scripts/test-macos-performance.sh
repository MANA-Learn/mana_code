#!/bin/bash
# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
# Precompiled, fixed-reference benchmarks. Compatible with macOS Bash 3.2.
set -euo pipefail
export LC_ALL=C
if [ "$(uname -s)" != Darwin ] || [ "$(uname -m)" != x86_64 ]; then
  printf 'This package requires an Intel Mac.\n' >&2
  exit 2
fi
cd "$(dirname "${BASH_SOURCE[0]}")"
root=$(pwd -P)
shasum -a 256 -c SHA256SUMS
report=$(mktemp -d "${TMPDIR:-/tmp}/mana-mac-performance.XXXXXXXX")
report=$(cd "$report" && pwd -P)
printf 'Retained report directory: %s\n' "$report"
# Both products use the same processor budget and isolated configuration.
# No shell/agent benchmark is selected; no model requests are made.
export GOMAXPROCS=4
export MANA_REFERENCE_BENCH_CLEANUP=1
export MANA_TEST_GHOSTTY="$root/bin/libghostty-vt.dylib"
export GIT_CONFIG_NOSYSTEM=1
export GIT_CONFIG_GLOBAL="$report/empty.gitconfig"
export GIT_CEILING_DIRECTORIES="${TMPDIR:-/tmp}"
: > "$GIT_CONFIG_GLOBAL"
{
  sw_vers
  uname -m
  git --version
  printf 'GOMAXPROCS=%s\n' "$GOMAXPROCS"
} > "$report/environment.txt"
chmod +x "$root"/bin/mana-* "$root"/bin/mayoi-*
core='^Benchmark(RelexTyping|LinesLargeFewEdits|Fuzzy100k)$'
app='^Benchmark(IdleFrame|IdleFrameTabs|ScrollFrame|TypeFrame|WrapScrollFrame|WrapTypeFrame|ProjectSwitch|RailFrame|NativeRailFrame12|ScmIdleFrame|ScmScrollFrame|ScmStatusFrame|ReviewScrollFrame|ReviewLayout)$'
for batch in mayoi mana mana-reverse mayoi-reverse; do
  product=${batch%-reverse}
  mkdir -p "$report/$batch/home" "$report/$batch/config"
  export HOME="$report/$batch/home"
  export XDG_CONFIG_HOME="$report/$batch/config"
  printf '\nStarting %s (core algorithms, then editor/SCM frames)\n' "$batch"
  for unit in highlight linediff workspace app; do
    if [ "$product" = mayoi ]; then
      case "$unit" in
        app) cwd="$root/reference/cmd/mayoi";;
        *) cwd="$root/reference/internal/$unit";;
      esac
    else
      case "$unit" in
        app) cwd="$root/mana/cmd/mana";;
        *) cwd="$root/mana/internal/mayoi/$unit";;
      esac
    fi
    bench="$core"
    if [ "$unit" = app ]; then bench="$app"; fi
    log="$report/$batch-$unit.log"
    (
      cd "$cwd"
      "$root/bin/$product-$unit" -test.run '^$' -test.bench "$bench" \
        -test.benchmem -test.benchtime 200ms -test.count 3 -test.timeout 40m
    ) 2>&1 | tee "$log"
    if grep -E 'FAIL|SKIP|panic:|cleanup.*(failed|error)|did not finish' "$log"; then
      printf 'Invalid benchmark batch; reports retained: %s\n' "$report" >&2
      exit 1
    fi
    awk -v product="$product" '
      /^Benchmark[^ ]*-[0-9]+[ \t]+/ {
        name=$1; sub(/^Benchmark/, "", name); sub(/-[0-9]+$/, "", name)
        if(name=="NativeRailFrame12") name="RailFrame"
        ns=""; bytes=""; allocs=""
        for(i=2;i<=NF;i++) {
          if($i=="ns/op") ns=$(i-1)
          if($i=="B/op") bytes=$(i-1)
          if($i=="allocs/op") allocs=$(i-1)
        }
        if(ns=="" || bytes=="" || allocs=="") exit 1
        printf "%s\t%s\t%s\t%s\t%s\n",product,name,ns,bytes,allocs
      }
    ' "$log" >> "$report/samples.tsv"
  done
done
# Check each expected scenario, rather than accepting only a total row count.
awk -F '\t' '
  BEGIN {
    split("RelexTyping LinesLargeFewEdits Fuzzy100k/w Fuzzy100k/widg Fuzzy100k/compidx Fuzzy100k/mod12widget IdleFrame IdleFrameTabs/1 IdleFrameTabs/10 IdleFrameTabs/30 ScrollFrame TypeFrame WrapScrollFrame WrapTypeFrame ProjectSwitch RailFrame ScmIdleFrame ScmScrollFrame ScmStatusFrame ReviewScrollFrame ReviewLayout",names," ")
    for(i in names) expected[names[i]]=1
  }
  { if(!($2 in expected) || ($1!="mayoi" && $1!="mana")) bad=1; count[$1 SUBSEP $2]++; total++ }
  END {
    for(name in expected) if(count["mayoi" SUBSEP name]!=6 || count["mana" SUBSEP name]!=6) bad=1
    if(total!=252 || bad) {print "Incomplete benchmark coverage" > "/dev/stderr"; exit 1}
  }
' "$report/samples.tsv"
sort -t $'\t' -k1,1 -k2,2 -k3,3n "$report/samples.tsv" | awk -F '\t' '
  function emit() {
    if(n) printf "%s\t%s\t%.3f\t%.3f\t%.3f\n",product,name,(v[3]+v[4])/2000000,v[1]/1000000,v[6]/1000000
  }
  { if($1!=product || $2!=name) {emit(); n=0; product=$1; name=$2}; v[++n]=$3 }
  END {emit()}
' > "$report/summary.tsv"
printf '\nproduct\tscenario\tmedian_ms\tmin_ms\tmax_ms\n'
cat "$report/summary.tsv"
shasum -a 256 -c "$root/SHA256SUMS" > "$report/final-checksums.log"
printf '\nNative Mac benchmark coverage PASS: 16 entrypoints / 21 scenarios / 252 samples.\n'
printf 'Coverage is not a claim of equal speed or complete performance parity.\n'
printf 'Reports: %s\n' "$report"
