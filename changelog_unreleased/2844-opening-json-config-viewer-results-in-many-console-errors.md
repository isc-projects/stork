[bug] piotrek

    Fixed displaying numeric and boolean values of the parameters
    whose names end with "-id" (e.g., pool-id, match-client-id) in
    the JSON viewers. They were shown as "Empty identifier" instead
    of their actual values, and errors were logged in the browser
    console.
    (Gitlab #2844)
