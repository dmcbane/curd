# Tip: 'eval "$(curd init zsh)"' in ~/.zshrc generates this for you.
# curr always runs 'curd get', so even keywords named after curd commands
# (curr ls) work, and it changes directory only when curd succeeds.
function curr() {
  local D
  D=$(command curd get "$@") || return
  [[ -n $D ]] || return 1
  cd -- "$D"
}

# Tab completion for curr: suggest saved keywords from `curd ls -k`.
# Requires the zsh completion system; ensure `autoload -U compinit && compinit`
# has run earlier in your ~/.zshrc.
_curr_complete() {
  local -a keywords
  keywords=(${(z)"$(curd ls -k)"})
  compadd -a keywords
}
compdef _curr_complete curr
