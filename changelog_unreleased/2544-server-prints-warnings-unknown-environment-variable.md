[bug] piotrek

    Fixed false "Unknown environment variable" warnings printed at
    startup for valid settings defined in nested setting groups, e.g.,
    the LDAP hook group mapping STORK_SERVER_HOOK_LDAP_GROUP_*.
    (Gitlab #2544)
