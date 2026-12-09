#! /bin/sh

# curr for plain POSIX sh (dash, ksh, ...); add it to ~/.profile. For bash,
# zsh, fish and PowerShell use 'curd init <shell>' instead.
# curr always runs 'curd get', so even keywords named after curd commands
# (curr ls) work, and it changes directory only when curd succeeds.
curr() {
  __curd_dir=$(command curd get "$@") || return
  [ -n "$__curd_dir" ] || return 1
  cd -- "$__curd_dir"
}

# Tab completion for curr when this file is sourced by bash. The bash-only
# syntax is kept in a string so POSIX shells never parse it. Keywords are
# matched as plain text: compgen -W would run $(...) and expand globs found
# inside them.
if [ -n "${BASH_VERSION-}" ]; then
  eval '
_curr_complete() {
  COMPREPLY=()
  [ "$COMP_CWORD" -eq 1 ] || return 0
  local cur=${COMP_WORDS[COMP_CWORD]}
  local w
  local -a words
  read -ra words <<< "$(command curd ls -k)"
  for w in "${words[@]}"; do
    [[ $w == "$cur"* ]] && COMPREPLY+=("$w")
  done
  return 0
}
complete -F _curr_complete curr
'
fi
