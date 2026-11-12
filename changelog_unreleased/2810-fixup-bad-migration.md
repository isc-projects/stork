[bug] william

    Corrected a bug which prevented Lease Tracking from tracking leases
    with IAID, Valid Lifetime, Preferred Lifetime, or Hardware Type
    values greater than the maximum value for a 32-bit signed integer.
    (Gitlab #2810)
