# Testing curr in tcsh and cmd.exe

**tcsh: alias "Command not found" in tests.** `tcsh -c 'source curr.csh; curr ls'` reports `curr: Command not found.` tcsh expands aliases when it parses a line, so an alias sourced earlier on the same line does not exist yet. Run the checks from a script file (`TestStaticCurrCsh` does).

**tcsh: keeping curd's exit status.** `set x = "`cmd`"` leaves `$status` as cmd's exit status, so `set ... && test -n "$x" && cd "$x"` changes directory only on success and makes `curr` fail with curd's status. An `if (...) cd` form never `cd`s on failure either, but returns 0.

**cmd.exe under Wine via podman.** The `scottyhardy/docker-wine` container runs as its own user, so the mounted work directory must be world-writable, and files it creates belong to a mapped user ID that the host cannot delete: remove them with `podman unshare rm -rf`. Set `WINEDEBUG=-all` to quiet Wine. In a batch file, invoke `curr` with `call`, or control never returns. curd on Windows reads `USERPROFILE`, so the checks point it at the work directory.
