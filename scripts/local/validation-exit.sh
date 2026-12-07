# Source from Bash validation scripts. The first argument is a cleanup function.
with_cleanup() (
    cleanup=$1
    shift
    finish() {
        local primary=$? cleanup_status=0
        trap - EXIT
        "$cleanup" || cleanup_status=$?
        if (( cleanup_status != 0 )); then
            printf 'Cleanup failed with exit %d (validation exit %d).\n' "$cleanup_status" "$primary" >&2
        fi
        if (( primary != 0 )); then exit "$primary"; fi
        exit "$cleanup_status"
    }
    trap finish EXIT
    set -e
    "$@"
)
