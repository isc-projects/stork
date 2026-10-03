[bug] wlipinski

    The lease puller no longer discards all leases fetched from a
    Kea daemon when a single streamed lease cannot be stored, i.e.
    it is missing, it cannot be converted, or it belongs to a local
    subnet ID that is not known to Stork. Such leases are skipped
    and reported in a summary warning once per pull, and the
    remaining leases are stored.
    (Gitlab #2694, #2674)
