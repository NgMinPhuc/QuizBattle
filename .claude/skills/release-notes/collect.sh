#!/bin/bash
# collect.sh [<since-ref>]: group Conventional Commits since a ref (default: latest tag) and suggest the next SemVer.
# Read-only. Output is for the release-notes skill to turn into a CHANGELOG entry.
set -uo pipefail
git rev-parse --git-dir >/dev/null 2>&1 || { echo "not a git repository" >&2; exit 2; }
since=${1:-$(git describe --tags --abbrev=0 2>/dev/null || true)}
if [ -n "$since" ]; then range="$since..HEAD"; current=${since#v}; else range="HEAD"; current="0.0.0"; fi
[[ "$current" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+) ]] || { echo "since ref '$since' is not a SemVer tag; treating current as 0.0.0" >&2; current="0.0.0"; }
IFS=. read -r MA MI PA <<<"${current%%[-+]*}"

breaking=() added=() fixed=() changed=() other=() invalid=()
TYPES='feat|fix|refactor|perf|test|docs|build|ci|chore|revert'
while IFS= read -r -d $'\x1e' rec; do
  [ -z "${rec//[$'\n']/}" ] && continue
  rec=${rec#$'\n'}
  sha=${rec%%$'\x1f'*}; rest=${rec#*$'\x1f'}; subject=${rest%%$'\x1f'*}; body=${rest#*$'\x1f'}
  refs=$(printf '%s\n' "$body" | grep -Ei '^(Refs|Closes|Fixes|Resolves):' | sed -E 's/^[^:]+:[[:space:]]*//' | grep -vix none | paste -sd, - | sed 's/,/, /g')
  line="$subject${refs:+ ($refs)} [$sha]"
  if ! [[ "$subject" =~ ^($TYPES)(\([^\)]*\))?(!)?:\  ]]; then invalid+=("$line"); continue; fi
  type=${BASH_REMATCH[1]}; bang=${BASH_REMATCH[3]}
  if [ -n "$bang" ] || printf '%s\n' "$body" | grep -q '^BREAKING[ -]CHANGE:'; then breaking+=("$line"); continue; fi
  case "$type" in
    feat) added+=("$line") ;; fix) fixed+=("$line") ;; refactor|perf|revert) changed+=("$line") ;; *) other+=("$line") ;;
  esac
done < <(git log --no-merges --format='%h%x1f%s%x1f%b%x1e' $range)

if [ ${#breaking[@]} -gt 0 ]; then
  if [ "$MA" -eq 0 ]; then next="0.$((MI+1)).0"; why="breaking change while 0.x → minor"
  else next="$((MA+1)).0.0"; why="breaking change → major"; fi
elif [ ${#added[@]} -gt 0 ]; then next="$MA.$((MI+1)).0"; why="new feature(s) → minor"
elif [ $(( ${#fixed[@]} + ${#changed[@]} + ${#other[@]} )) -gt 0 ]; then next="$MA.$MI.$((PA+1))"; why="fixes/other only → patch"
else next="$current"; why="no commits since ${since:-start}; nothing to release"; fi

echo "range:    ${since:-<first commit>}..HEAD"
echo "current:  $current"
echo "next:     $next   ($why)"
section() { local title=$1; shift; [ $# -eq 0 ] && return; echo; echo "## $title ($#)"; printf -- '- %s\n' "$@"; }
section "BREAKING" "${breaking[@]+"${breaking[@]}"}"
section "Added (feat)" "${added[@]+"${added[@]}"}"
section "Fixed (fix)" "${fixed[@]+"${fixed[@]}"}"
section "Changed (refactor/perf/revert)" "${changed[@]+"${changed[@]}"}"
section "Other (usually omitted: chore/ci/test/build/docs)" "${other[@]+"${other[@]}"}"
section "Not Conventional Commits (classify by hand)" "${invalid[@]+"${invalid[@]}"}"
