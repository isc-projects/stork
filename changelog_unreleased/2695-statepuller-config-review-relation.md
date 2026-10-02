[bug] wlipinski

    The state puller no longer schedules a configuration review of
    every Kea daemon on each pull when neither the daemon
    configuration nor the config review checkers have changed. The
    previous config review of a daemon was not loaded from the
    database, so the check meant to skip such reviews never matched.
    (Gitlab #2695)
