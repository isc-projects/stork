[func] piotrek

    LDAP authentication is now built into the Stork server, and the
    stork-server-ldap hook is no longer needed. The server skips the
    obsolete hook if it is still present in the hook directory.
    Plugin-based hooks are deprecated and will be removed in the
    future.
    (Gitlab #2800)
