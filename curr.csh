# csh/tcsh has no shell functions, so curr is an alias. \!* forwards all
# arguments to 'curd get', which treats them as a keyword even when it names
# a curd command (curr ls), and the backquotes capture the path to cd into.
# set keeps curd's exit status, so the && chain changes directory only when
# curd succeeds and prints a path; otherwise curr fails with curd's message.
alias curr 'set __curd_dir = "`curd get \!*`" && test -n "$__curd_dir" && cd "$__curd_dir"'

# Tab completion for curr: suggest saved keywords from `curd ls -k`.
# The `complete` builtin is a tcsh feature (plain csh ignores it).
# p/1/.../ completes the first positional argument from the command output.
complete curr 'p/1/`curd ls -k`/'
