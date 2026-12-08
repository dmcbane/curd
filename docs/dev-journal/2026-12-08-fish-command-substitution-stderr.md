# fish: stderr from a command substitution ignores the caller's redirection

**Symptom.** `curr missing 2>/dev/null` in fish still printed curd's "does not exist" message, and `set msg (curr missing 2>&1)` captured nothing. bash and zsh behaved as expected.

**Root cause.** The fish `curr` used `set -l dir (command curd get $argv)`. In fish (checked on 4.9.3), stderr from a command substitution inside a function goes to the shell's own stderr, not through redirections applied to the function call.

**Fix.** Pipe into `read` instead: `command curd get $argv | read -l dir`, then take curd's exit status from `$pipestatus[1]`. Pipeline stderr follows the caller's redirections, and `read` keeps spaces in the path. Used in both the `curd init fish` output and `curr.fish`.

**Follow-up.** `TestGenerateInit_FishIntegration` and `TestStaticCurrFiles/curr.fish` assert the redirected message, so a revert to `(...)` fails the tests.
