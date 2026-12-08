# Tip: 'curd init fish | source' in config.fish generates this for you.
# curr always runs 'curd get', so even keywords named after curd commands
# (curr ls) work, and it changes directory only when curd succeeds.
function curr
    command curd get $argv | read -l D
    set -l curd_status $pipestatus[1]
    test $curd_status -eq 0; or return $curd_status
    test -n "$D"; or return 1
    cd $D
end

# Tab completion for curr: suggest saved keywords from `curd ls -k`.
# -f disables file completion so only keywords are offered.
complete -c curr -f -a '(curd ls -k | string split -n " ")'
