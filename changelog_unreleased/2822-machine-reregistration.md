[sec] piotrek

    Improved the security of the machine registration REST API
    endpoint. Disabling the machine registration setting now prevents
    machine re-registration attempts where the agent token differs from
    the value known to the Stork server, unless the server token is
    provided. The agent certificate is no longer signed for rejected
    registration requests. The Stork UI now displays a reminder to
    disable the machine registration setting whenever possible.
    (Gitlab #2822)
