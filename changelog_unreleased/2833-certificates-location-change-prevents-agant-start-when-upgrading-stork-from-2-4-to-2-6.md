[bug] ! slawek

    Reverted the certificate and token paths that were changed
    unintentionally in the 2.5.1 release. The files already saved in the
    changed locations are moved to the original ones.
    (Gitlab #2833)
