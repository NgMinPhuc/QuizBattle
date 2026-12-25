#!/bin/bash
# Before running a command: block destroying data, exposing .env, writing directly to main or dev.
# A safety net against accidents, not a security boundary.
. "$(dirname "$0")/shared-functions.sh"
cmd=$(field .tool_input.command)
[ -z "$cmd" ] && exit 0
dir=$(field .cwd); [ -d "$dir" ] || dir=$ROOT

# Split into single commands, dropping heredoc bodies and prefixes such as sudo, VAR=x
segments=$(printf '%s\n' "$cmd" | perl -0777 -ne '
  s/(<<-?[ \t]*([\x27"]?)(\w+)\2)([^\n]*)\n.*?\n[ \t]*\3[ \t]*(?=\n|\z)/$1$4/gs;
  for my $s (split /(?:&&|\|\||[;|\n`]|\$\(|\(|\))/, $_) {
    $s =~ s/^\s+//;
    1 while $s =~ s/^(?:sudo|env|command|exec|time|nohup|xargs)(?:\s+-\S+)*\s+// || $s =~ s/^[A-Za-z_]\w*=\S*\s+//;
    print "$s\n" if length $s;
  }')
has() { printf '%s\n' "$segments" | grep -Eq -- "$1"; }

has '^rm +(-[a-zA-Z]+ +)*(/|~|\$HOME|/\*|\.|\./|\.git)/?( |$)' && deny "Never delete the root, home, the whole project or .git."
printf '%s\n' "$segments" | grep -Ev '^(echo|printf|grep|rg|git)( |$)' | grep -Eiq '(DROP +(TABLE|DATABASE|SCHEMA)|TRUNCATE +(TABLE )?|FLUSHALL|FLUSHDB)' && \
  deny "This deletes data: leave it to the user."
has '^docker.* (down|rm) .*(-v|--volumes)( |$)|^docker +(volume +(rm|prune)|system +prune)' && deny "This deletes data in a Docker volume: leave it to the user."
has '^(cat|less|more|head|tail|bat|grep|rg|awk|cp|mv|source|\.) (.*[ /])?\.env(\.(local|dev|development|test|staging|prod|production))?( |$)' && deny "Never read or copy .env. See .env.example for variable names."
printf '%s\n' "$segments" | grep -E '^go +test( |$)' | grep -vq -- '-race' && deny "Run go test with -race."

# Git
T=$(mktemp)
printf '%s\n' "$segments" | { grep -E '^git ' || true; } | while IFS= read -r seg; do
  read -ra w <<<"$seg"; i=1; g=$dir
  while [ $i -lt ${#w[@]} ]; do case "${w[$i]}" in
    -C) g=${w[$((i+1))]}; [[ "$g" == /* ]] || g=$dir/$g; i=$((i+2)) ;; -c) i=$((i+2)) ;; -*) i=$((i+1)) ;; *) break ;; esac; done
  sub=${w[$i]}; rest=" ${w[*]:$((i+1))} "
  # Branch the command will run on, including an earlier `git switch -c x`
  if [ "$sub" = switch ] || [ "$sub" = checkout ]; then
    [[ "$rest" == *" -- "* ]] || { set -- $rest; for a in "$@"; do case "$a" in -*) ;; *) next=$a; break ;; esac; done; }
    continue
  fi
  branch=${next:-$(git -C "$g" symbolic-ref --short -q HEAD 2>/dev/null)}
  case "$sub" in commit|push|merge|rebase|cherry-pick|revert|am)
    [[ "$rest" == *" --no-verify "* ]] && { echo "Never use --no-verify."; break; } ;; esac
  case "$sub" in
    commit|merge|rebase|cherry-pick|revert|am)
      # The first commit of a repo is allowed on main
      [[ "$branch" =~ ^(main|dev)$ ]] && git -C "$g" rev-parse -q --verify HEAD >/dev/null 2>&1 && { echo "Never write directly to $branch. Create a branch: git switch -c feat/<name>."; break; } ;;
    push)
      [[ "$rest" =~ \ (--force|-f|--all|--mirror|--delete|-d)\  ]] && { echo "Never use git push${BASH_REMATCH[0]}."; break; }
      { [[ "$rest" =~ [\ :](main|dev)\  ]] || { [[ "$branch" =~ ^(main|dev)$ ]] && [ "$(wc -w <<<"$rest")" -le 1 ]; }; } && { echo "Never push to main or dev. Open a PR."; break; } ;;
    reset) [[ "$rest" == *" --hard "* ]] && { echo "git reset --hard loses uncommitted changes: leave it to the user."; break; } ;;
    clean) [[ "$rest" =~ \ -[a-zA-Z]*f ]] && { echo "git clean -f deletes uncommitted files: leave it to the user."; break; } ;;
  esac
done > "$T"
msg=$(cat "$T"); rm -f "$T"
[ -n "$msg" ] && deny "$msg"
exit 0
