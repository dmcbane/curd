#! /usr/bin/env bash

# Tip: 'eval "$(curd init bash)"' in ~/.bashrc generates this for you.
# curr always runs 'curd get', so even keywords named after curd commands
# (curr ls) work, and it changes directory only when curd succeeds.
curr() {
  local D
  D=$(command curd get "$@") || return
  [ -n "$D" ] || return 1
  cd -- "$D"
}

# Tab completion for curr: suggest saved keywords from `curd ls -k`.
# `complete` is a bash builtin, so only register it when running under bash.
if [ -n "$BASH_VERSION" ]; then
  _curr_complete() {
    COMPREPLY=()
    if [ "$COMP_CWORD" -eq 1 ]; then
      local cur=${COMP_WORDS[COMP_CWORD]}
      COMPREPLY=($(compgen -W "$(curd ls -k)" -- "$cur"))
    fi
    return 0
  }
  complete -F _curr_complete curr
fi
