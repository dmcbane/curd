# compgen -W runs code; dash parses a whole if-block

**Symptom 1.** A keyword like `$(touch${IFS}x)` in `.curdrc` created `x` whenever bash tab-completed `curr` or `curd`, and a keyword `x*` completed to a file name in the current directory.

**Root cause.** `compgen -W "$(curd ls -k)"` expands each word of its list (parameter and command substitution, globbing) before matching. Any text curd prints there is effectively evaluated.

**Fix.** Split curd's output with `read -ra words <<< "$(curd ls -k)"` (no globbing) and filter with `[[ $w == "$cur"* ]]`. Also, `config.ValidateKeyword` keeps such keywords from being saved, and `ls -k`/completion skip old ones. `TestBashCompletionNeverEvaluatesKeywords` feeds every bash completion function a hostile stub.

**Symptom 2.** `. curr.sh` in dash failed with `Syntax error: "(" unexpected`, though the bash-only completion code sat inside `if [ -n "$BASH_VERSION" ]`.

**Root cause.** A POSIX shell parses the entire `if` compound command before running it, so bash array syntax in a branch that never runs is still a syntax error.

**Fix.** Keep the bash-only code in a single-quoted string passed to `eval`. `TestStaticCurrSh_Dash` runs `curr.sh` in dash from the `debian:trixie-slim` image via podman (skipped when the image is not pulled).
