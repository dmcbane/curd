# docopt with a nil argv silently exits the test binary

**Symptom:** `go test ./args` printed the usage text and reported `FAIL` with
no failing test named. Tests after the first parse-with-no-arguments case
never ran.

**Root cause:** `docopt.Parser.ParseArgs(usage, argv, version)` treats a
`nil` argv as "use `os.Args[1:]`". A test helper with variadic
`argv ...string` passes `nil` when called with no arguments, so docopt parsed
the test binary's own `-test.*` flags. That is a usage error, and with
`HelpHandler: docopt.PrintHelpAndExit` docopt calls `os.Exit`, killing the
whole test run.

**Fix:** Tests pass an empty, non-nil slice (`[]string{}`) to `parseArgv`.
Production still passes `nil` deliberately, from `NewArgs`.

**Follow-up:** Any new code calling `parseArgv` or `parseDocoptArgs` from
tests must never pass `nil`.
