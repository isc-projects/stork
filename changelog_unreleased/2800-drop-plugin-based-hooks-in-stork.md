[func] ! piotrek

    LDAP authentication is now built into the Stork server, and the
    stork-server-ldap hook is no longer needed. The server skips the
    obsolete hook if it is still present in the hook directory.
    Plugin-based hooks are deprecated and will be removed in the
    future. Backward incompatible change: the --ldap.url option
    (STORK_SERVER_HOOK_LDAP_URL) no longer defaults to
    ldap://127.0.0.1:1389. LDAP authentication is disabled unless
    the URL is set explicitly.
    (Gitlab #2800)
