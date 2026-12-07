Stork 2.7.0 released on 2026-12-09.

* 738 [sec] slawek

    Deactivated multipath TCP support to protect users against the
    CVE-2026-98432 vulnerability.
    (Gitlab #2787)

* 737 [sec] marcin

    Fixed CVE-2026-112196 vulnerability. The vulnerability allowed for
    accessing events stream by unauthenticated users.
    (Gitlab #2808)

* 736 [sec] piotrek

    Improved the security of the machine registration REST API endpoint.
    Disabling the machine registration setting now prevents machine
    re-registration attempts where the agent token differs from the value
    known to the Stork server, unless the server token is provided. The
    agent certificate is no longer signed for rejected registration
    requests. The Stork UI now displays a reminder to disable the machine
    registration setting whenever possible.
    (Gitlab #2823)

* 735 [bug] slawek

    Fixed the server crash that occurred when the Kea daemon's config
    review was performed before its config was fetched.
    (Gitlab #2664)

* 734 [bug] wlipinski

    The lease puller no longer discards all leases fetched from a Kea
    daemon when a single streamed lease cannot be stored, i.e.  it is
    missing, it cannot be converted, or it belongs to a local subnet ID
    that is not known to Stork. Such leases are skipped and reported in a
    summary warning once per pull, and the remaining leases are stored.
    (Gitlab #2694, #2674)

* 733 [ui] tomek

    Tweaked the password strength indicator to show up above the password
    field, so it no longer overlaps with the policy information.
    (Gitlab #2507)

* 732 [func] slawek

    Added support for some pool-scoped DDNS parameters in Kea
    configuration.
    (Gitlab #1942)

* 731 [bug] piotrek

    Fixed automatic lease fetching on the host reservation page.
    (Gitlab #2079)

* 730 [bug] william

    Corrected a mismatch between the design of the Lease List feature and
    user expectations; the Lease List now no longer displays leases which
    have been deleted from Kea. It also no longer displays
    Expired/Reclaimed or Released leases.
    (Gitlab #2605)

* 729 [build] tomek

    Added optional SBOM support. If Syft is detected, the SBOM files are
    generated.
    (Gitlab #1663)

* 728 [ui] william

    Add "heat map" visualizations of IPv4 address allocations based on
    Lease Tracking data. The Dashboard page shows an overview of lease
    allocations in all IPv4 subnets known to Stork, and the individual
    subnet pages show the lease allocations in that subnet.
    (Gitlab #2809)

* 727 [bug] piotrek

    Fixed displaying numeric and boolean values of the parameters whose
    names end with "-id" (e.g., pool-id, match-client-id) in the JSON
    viewers. They were shown as "Empty identifier" instead of their
    actual values, and errors were logged in the browser console.
    (Gitlab #2840)

* 726 [bug] slawek

    Added more verbose and descriptive logging around the Stork agent
    certificate and token paths that changed unintentionally in the 2.5.1
    release. It is up to the user to move the files or re-register the
    agent.
    (Gitlab #2761)

* 725 [doc] tomek

    Agent instructions and several other LLM-related files added.
    (Gitlab #2814)

* 724 [build] andrei, piotrek, william, slawek

    Updated Go to 1.26.11 and dependencies for frontend, backend, Python
    and Ruby.
    (Gitlab #2743, #2774, #2824)

* 723 [func] ! piotrek

    LDAP authentication is now built into the Stork server, and the
    stork-server-ldap hook is no longer needed. The server skips the
    obsolete hook if it is still present in the hook directory.
    Plugin-based hooks are deprecated and will be removed in the future.
    Backward incompatible change: the --ldap.url option
    (STORK_SERVER_HOOK_LDAP_URL) no longer defaults to
    ldap://127.0.0.1:1389. LDAP authentication is disabled unless the URL
    is set explicitly.
    (Gitlab #2800)

* 722 [bug] wlipinski, slawek

    The state puller no longer repeats a configuration review on every
    daemon state pull.
    (Gitlab #2695)

* 721 [bug] william

    Corrected a bug which prevented Lease Tracking from tracking leases
    with IAID, Valid Lifetime, Preferred Lifetime, or Hardware Type
    values greater than the maximum value for a 32-bit signed integer.
    (Gitlab #2810)

* 720 [build] tsawka

    Enabled Git submodule initialization in the system tests CI job,
    fixes tests relying on LDAP hook.
    (Gitlab #2782)

* 719 [doc] tomek

    Mail in SECURITY.md updated.
    (Gitlab #2765)

* 718 [bug] piotrek

    Fixed false "Unknown environment variable" warnings printed at
    startup for valid settings defined in nested setting groups, e.g.,
    the LDAP hook group mapping STORK_SERVER_HOOK_LDAP_GROUP_*.
    (Gitlab #2544)

* 717 [doc] tomek

    A Code of Conduct was added.
    (Gitlab #2805)

* 716 [sec] piotrek

    The REST API endpoint returning the latest ISC software versions now
    requires authentication.
    (Gitlab #2764)

Stork 2.6.0 released on 2026-10-14.

* 715 [ui] piotrek

    Added an indicator of applied filters to the tables, which is
    visible even when the filters toolbar is hidden.
    (Gitlab #2358)

* 714 [doc] piotrek

    Added links to the OIDC specifications in the OIDC settings
    description.
    (Gitlab #2570)

* 713 [build] piotrek, marcin

    Updated Go to 1.26.9 and dependencies for frontend, backend, Python,
    Ruby.
    (Gitlab #2632, #2659, #2666, #2700)

* 712 [func] slawek

    Added a new utility to Stork Tool to migrate the external IDs of
    the existing LDAP system users to new unique identifier.
    (Gitlab #2434)

* 711 [bug] marcin

    Fixed the agent installation script returned in the
    "Installing Stork Server on a New Machine" view. This
    script could fail to download the Stork agent package
    bundled in the server, due to an invalid Stork server URL.
    The URL in the script is now properly sanitized. The
    script was also updated to correctly handle registering
    and starting the agent on Alpine Linux.
    (Gitlab #2591)

* 710 [func] jrickett, slawek

    Added support for decoding of relay agent info sub-options in the
    lease user context.
    (Gitlab #2529)

* 709 [func] slawek

    Added support for DHCP option class tagging including the
    configuration of the never-send parameter.
    (Gitlab #1941)

* 708 [sec] piotrek

    Added CSRF protection mechanism in Stork server.
    (Gitlab #2651)

* 707 [ui] marcin

    The `control-sockets` Kea parameter is not shown on the list
    of global parameters until the support for displaying arrays
    of maps is implemented. Previously this parameter was shown
    but its contents were unreadable.
    (Gitlab #2415)

* 706 [bug] marcin

    Fixed the fuzz:backend rake task which executes the fuzzing tests
    for the specified package.
    (Gitlab #2608)

* 705 [sec] piotrek

    Improved the security of the session cookies. When the Stork server
    has TLS enabled, the cookies now have the Secure attribute set.
    (Gitlab #2561)

* 704 [bug] william

    Fix a bug where sorting the Lease List table by lease state would
    seemingly shuffle the rows randomly.
    (Gitlab #2589)

* 703 [bug] william

    Fixed a bug which caused the Stork server to ignore certain fields
    when fetching leases from the agents.
    (Gitlab #2641)

* 702 [ui] marcin

    Link from the zones list now directs to a selected daemon
    instead of filtering the zones by daemon.
    (Gitlab #2518)

* 701 [bug] marcin

    Zone transfer timestamps are now displayed with milliseconds
    precision in the UI.
    (Gitlab #2662)

* 700 [ui] william

    Filtering the Lease List by 'Valid' now only shows valid leases,
    instead of incorrectly showing all leases.
    (Gitlab #2646)

* 699 [doc] marcin

    Documented zone transfer monitoring in the Stork ARM.
    The stork-agent user is added to the systemd-journal
    group, so it can read track zone transfers in the
    systemd journal.
    (Gitlab #2400)

* 698 [func] marcin

    Added buttons directing to zones from the daemons pages.
    (Gitlab #2344)

* 697 [bug] wlipinski

    Fixed a bug where a DHCP option defined as a "record" with the
    array flag set (e.g. slp-directory-agent, a mandatory flag
    followed by one or more IPv4 addresses) misidentified any CSV
    value beyond the record's fixed fields as belonging to the
    record's first field type again, instead of repeating the
    record's last field type. This caused the whole subnet
    containing such an option to be silently dropped during a
    periodic Kea configuration pull.
    (Gitlab #2644)

* 696 [bug] piotrek

    Fixed the user filter on the Events page, which showed an empty
    entry for users authenticated via OIDC. Displayed authentication
    method is now consistent across Stork UI.
    (Gitlab #2628)

* 695 [bug] wlipinski

    Fixed a bug causing Kea to reject updated subnet configuration sent
    by Stork when option value was specified as numeric 1 or 0 in Kea,
    and the definition was unspecified for that option. In that case,
    Stork converted these values to "true" or "false". Kea rejected
    these values because it could not determine whether they were
    appropriate given that original values were numeric. If Stork does
    not know option definition, it treats 1 and 0 as numeric values
    and does not convert them to boolean. Conversion to boolean only
    performed for known option formats containing explicit boolean
    types.
    (Gitlab #2652)

* 694 [bug] slawek

    Fixed support for generating UUID for UI served over HTTP.
    (Gitlab #2593)

* 693 [sec] piotrek

    Improved the security of machines REST API endpoints. Machine's
    Agent Token is now sent and displayed only for super-admin roles.
    (Gitlab #2077)

* 692 [bug] marcin

    Fixed two bugs in the BIND 9 configuration parsing. The first bug
    precluded the use of address match lists with negated embedded match
    list or ACL. The second bug precluded the use of wildcard imports.
    Both can now be used in BIND 9 configuration and Stork agent will
    handle them properly.
    (Gitlab #2322)

* 691 [bug] slawek

    Fixed displaying uptime for DNS daemons in dashboard.
    (Gitlab #2626)

* 690 [bug] marcin

    Fixed DNS zone transfers tracking using systemd logs. Stork agent
    enforces the use of RFC3339-compliant timestamp format in the
    journalctl output that allows for correctly parsing the timestamps
    pertaining to the zone transfers.
    (Gitlab #2661)

* 689 [func] marcin

    Regular pruning old zone transfers according to the maximum age
    configured in the UI.
    (Gitlab #2540)

* 688 [bug] slawek

    Fixed initialization of the example DHCP options for the host
    reservations defined in the demo's database.
    (Gitlab #2351)

* 687 [func] slawek

    Added some Kea DHCPv6 daemons with the Config Backend hook loaded
    to the demo.
    (Gitlab #2597)

* 686 [ui] slawek

    Fixed DNS Zone Transfers tab links.
    (Gitlab #2627)

* 685 [ui] slawek

    Migrated from PrimeNG to OptimusUI.
    (Gitlab #2611)

* 684 [bug] slawek

    Resolving includes in the Kea configuration file now handles
    commented lines.
    (Gitlab #2573)

Stork 2.5.1 released on 2026-08-12.

* 683 [ui] william

    Collect and show all lease memfile columns, not just a basic subset.
    (Gitlab #2447)

* 682 [build] rootwyrm, slawek

    The Stork Alpine package can now preserve externally managed users
    during uninstall.
    (Gitlab #2486)

* 681 [sec] slawek

    Improved the security of the agent's GRPC certificate generation.
    The server now ignores IP addresses and DNS names provided in the
    Subject Alternative Name (SAN) fields of the Certificate Signing
    Request (CSR). Instead, they are assigned on the server side
    based on the agent's address. It blocks the attacker from requesting
    a certificate for any IP address or DNS names under the guise of
    registering a legitimate agent.
    (Gitlab #2564)

* 680 [build] slawek

    Fixing the removal of directories when the Stork server package is
    uninstalled.
    (Gitlab #2484)

* 679 [doc] slawek

    Updated ARM section of subnet filtering.
    (Gitlab #2362)

* 678 [bug] slawek

    Fixed a server crash when a subnet was created via API without any
    specific parameters.
    (Gitlab #2580)

* 677 [doc] slawek

    Updated ARM sections of host reservation filtering descriptions.
    (Gitlab #2363)

* 676 [build] tomek, piotrek

    Updated to Angular 21, PrimeNG 21 and several dependencies.
    (Gitlab #2488)

* 675 [build] andrei, piotrek, slawek, william

    Updated Go to 1.26.5 and dependencies for frontend, backend,
    Python, Ruby.
    (Gitlab #2495, #2525, #2543, #2554, #2567, #2581, #2595, #2609,
    #2614)

* 674 [bug] slawek

    Fixed a crash that happened when the gRPC connection to a daemon was
    closed while it was still monitored. Skip lease fetching for
    inactive and not monitored daemons.
    (Gitlab #2447)

* 673 [func] marcin

    Improved tracking zone transfers in the BIND 9 logs. Two new
    transfer states are determined: up-to-date and failed. The former
    marks the zone transfers for which the secondary found that it
    already has a current copy of the zone. The latter marks the
    transfers for which the status was neither success nor up to date.
    In both cases, the tracker also captures subsequent log messages
    containing the transfer statistics, so they can be displayed in
    the UI.
    (Gitlab #2579)

* 672 [ui] marcin

    Added a new view listing the DNS zone transfers. It contains
    controls for filtering and sorting the zone transfers.
    (Gitlab #2557)

* 671 [func] slawek

    The subnet form groups the daemons that share the same Config
    Backend database and server tag, preventing them from being
    configured individually.
    (Gitlab #2552)

* 670 [func] tomek, slawek

    The build system no longer downloads specific NodeJS and Go compiler
    and uses the version available in the OS instead. This makes it
    possible to build Stork with different NodeJS and Go versions. Also,
    the compilation should be a bit faster and smaller as there is a
    couple less items to download.
    (Gitlab #2470, #2600)

* 669 [func] marcin

    Created REST API call returning the list of DNS zone transfers.
    (Gitlab #2398)

* 668 [func] sebastien.degroof

    The Prometheus Kea Exporter now collects Kea's lease allocation
    and lease allocation failure statistics, consistent with how
    address statistics are exposed. Both global and per-subnet samples
    are supported.
    (Gitlab #2551)

* 667 [bug] william

    Correct a bug which prevented the Leases List from updating. Due
    to improper error handling, the entire leasefile update from the
    agent would be ignored if any lease in the update had been seen
    before.
    (Gitlab #2523)

* 666 [func] marcin

    Stork server connects to the monitored BIND 9 instances and
    receives zone transfer events over the streaming connection.
    The zone transfer events are stored in the Stork server's
    database.
    (Gitlab #2396)

* 665 [bug] william

    Correct an oversight which prevented Stork from activating Lease
    Tracking when used with Kea versions older than 3.1.0, even when
    Kea is configured with an absolute lease memfile path.
    (Gitlab #2498)

* 664 [func] piotrek

    Improved displaying system groups that Stork user belongs to.
    In case user belongs to more than one group, all group names will
    be displayed.
    (Gitlab #1957)

* 663 [func] piotrek

    Added new settings to configure OpenID Connect authentication.
    Now it is possible to set a unique OpenID Provider identifier. It is
    also possible to manually set OpenID Provider endpoints if the
    Provider doesn't support OIDC Discovery.
    (Gitlab #2538, #2536)

* 662 [doc] slawek

    Extended the subnet help tips to explain whether the JSON
    configuration or the Config Backend database is altered
    when the subnet is updated from the Stork UI.
    (Gitlab #2476)

* 661 [func] piotrek

    Improved the User account edit form. Group assignment is no longer
    possible for external users when the external authentication
    service is managing the group assignment.
    (Gitlab #2339)

* 660 [func] slawek

    Allow creating, editing, and deleting subnets from the Config
    Backend database for Kea with both cb_cmds and subnet_cmds hooks
    loaded.
    (Gitlab #2527)

* 659 [func] marcin

    Stork agent exposes API to establish the streaming connection to
    receive zone transfer events over gRPC.
    (Gitlab #2395)

* 658 [build] tsawka

    Move system tests to stork-tests repository
    (Gitlab #1910)

* 657 [func] slawek

    Support for deleting subnets in the Config Backend database.
    (Gitlab #2475)

* 656 [func] slawek

    Support for modifying subnets in the Config Backend database.
    (Gitlab #2474)

* 655 [func] marcin

    Stork server gathers network interfaces and IP addresses assigned
    to the interfaces on the monitored machines, and stores them in
    the database. The IP addresses are not displayed anywhere yet.
    It is a building block of the DNS zone transfer monitoring to be
    implemented in the future GL issues.
    (Gitlab #2394)

* 654 [bug] slawek

    Added clipping the utilization value when it exceeds the smallint
    (2 bytes) range to avoid interrupting statistics fetching. Such a
    value indicates duplication daemons in the Stork database or
    overlapping subnet pools for Kea daemons that are not combined into
    an HA pair.
    (Gitlab #2425)

* 653 [ui] slawek

    Extended the Kea daemon Data Storage view to display database user
    and port details, and indicate whether TLS client certificates are
    configured for each database backend entry.
    (Gitlab #2418)

* 652 [func] slawek

    Display all Kea control sockets in UI.
    (Gitlab #2273)

Stork 2.5.0 released on 2026-06-03.

* 651 [doc] piotrek

    Added a brief documentation section in ARM for OpenID Connect
    authentication in Stork.
    (Gitlab #2485)

* 650 [bug] slawek

    Fixed a bug that could cause the server to panic during user
    authentication via LDAP. Authentication could be rejected if the
    user's Distinguished Name differed from the value known to the Stork
    server.
    (Gitlab #2303)

* 649 [func] william

    The Stork server now has a user interface for displaying leases
    which it collected from Kea.  See DHCP > Leases List.
    (Gitlab #2059)

* 648 [func] piotrek

    Added support for OpenID Connect external authentication to Stork
    server.
    (Gitlab #2455, #2457, #2463, #2465, #2473, #2480)

* 647 [build] marcin

    Updated backend, UI, python and ruby dependencies.
    (Gitlab #2469)

* 646 [func] marcin

    Stork agent uses the BIND 9 directory option to determine
    absolute paths to the log files where DNS zone transfers
    are logged.
    (Gitlab #2460)

* 645 [func] slawek

    Support for creating subnets in the Config Backend database.
    (Gitlab #2424)

* 644 [func] marcin

    Implemented zone transfers monitoring in the agent. The agent
    now collects the information about ongoing and completed zone
    transfers, and holds it in memory. Since there is no gRPC API
    to retrieve the zone transfer information from the agent, the
    information is not yet available to the server. The API and the
    necessary Stork server updates will be implemented in the future
    GL issues.
    (Gitlab #2393)

* 643 [build] piotrek

    Updated dependencies including Go 1.25.10, and several
    JavaScript and Python packages.
    (Gitlab #2454)

* 642 [bug] slawek

    Fixed the authentication-methods directory permissions in
    packaging scripts. The stork-server process could not write
    LDAP hook icons because the directory was owned by root after
    package installation. Added mkdir and chown in all post-install
    scripts and os.MkdirAll in Go code as defense-in-depth.
    (Gitlab #1621)

* 641 [func] marcin

    Stork agent parses BIND 9 logging configuration to determine
    the log files where zone transfer events are logged. The zone
    transfers are tracked in these files when zone transfer tracking
    is enabled using the --enable-xfr-tracking parameter. Still, it
    is possible to specify alternate file locations by explicitly
    setting the --xfr-in-tracking-path and --xfr-out-tracking-path
    command line arguments of the Stork agent.
    (Gitlab #2444)

* 640 [func] slawek

    Added verification of the environment variables provided by a shell
    and in the environment file to print a descriptive feedback in case
    of a typo or using a deprecated variable.
    (Gitlab #1587)

* 639 [ui] slawek

    Display the Kea daemon's server tag on the daemon page.
    (Gitlab #2420)

* 638 [func] marcin

    Added new parameters to the Stork agent enabling zone transfer
    monitoring in the explicitly specified files or systemd logs.
    The captured logs are not yet interpreted.
    (Gitlab #2392)

* 637 [func] slawek

    Added a new container to the demo that runs Kea DHCPv4 server
    with the Config Backend (cb_cmds) hook.
    (Gitlab #2416)

* 636 [func] marcin

    Implemented log tracker in the Stork agent. It will be used to
    monitor BIND 9 logs to capture the zone transfer events. However,
    as a generic solution, it can be used in the future for tracking
    any kind of events logged in the files or systemd logs.
    (Gitlab #2391)

* 635 [func] slawek

    The Stork server now extracts the server tag from the Kea
    DHCP daemon configuration and stores it in the database. It is the
    backbone of the Kea Config Backend support.
    (Gitlab #2419)

* 634 [build] piotrek

    Updated dependencies including Go 1.25.9, and several
    JavaScript, Python, Ruby and Go packages.
    (Gitlab #2445)

* 633 [bug] marcin

    Fixed detection and monitoring of the kea-dhcp-ddns process.
    (Gitlab #2433)

* 632 [func] william

    The Stork server now collects leases from the agents and stores them
    in the Stork server database. They will be displayed by UI added in
    a later change.
    (Gitlab #2058)

* 631 [build] andrei

    Go Swagger version was bumped up to v0.33.2.
    (Gitlab #2111)

* 630 [func] piotrek

    Zone RRs viewer filtering panel was changed to compact style to
    match other filtering panels in Stork UI.
    (Gitlab #2282)

* 629 [ui] slawek

    Fixed long shared network names overlapping adjacent columns
    on the Dashboard. Names are now truncated with an ellipsis and
    expand to the full text on hover.
    (Gitlab #2385)

* 628 [sec] slawek

    Enhanced protection against Path Traversal attack in RestAPI.
    (Gitlab #2309)

* 627 [bug] slawek

    Fixed the Stork server crash when the monitored daemon had no
    control sockets specified.
    (Gitlab #2403)

* 626 [bug] marcin

    Stork no longer erases Kea configuration parameters it does not
    recognize when it updates Kea configuration. This is important
    when Stork version is behind Kea version, and new parameters
    were introduced to Kea.
    (Gitlab #2328)

* 625 [func] marcin

    Implemented systemd logs reader and watcher using journalctl.
    It will be used to monitor BIND9 logs to capture zone transfer
    events.
    (Gitlab #2389)

* 624 [bug] slawek

    Fixed Kea, BIND 9, and PowerDNS detection failing to parse the CLI
    flags when the path to the binary contained a directory named same
    as the binary (e.g., /var/lib/named/sbin/named).
    (Gitlab #2374)

* 623 [bug] andrei

    The agent can now detect Kea daemons started with a relative
    executable path; previously, it tried to guess that the
    executable would be located in the current working directory
    from which the process was started.
    (Gitlab #2289)

* 622 [func] ! slawek

    The default hook directory path is now relative to the binary
    location rather than an absolute path. The hook directory is created
    during the package installation if it doesn't exist.
    (Gitlab #1699)

* 621 [func] marcin

    Implemented log file reader and watcher, working similar to the
    tail -f. It will be used to monitor BIND9 log files to capture
    zone transfer events.
    (Gitlab #2388)

* 620 [bug] slawek

    Decreased the logging level for a message produced when it is unable
    to find a subnet reported in the Kea statistics response to prevent
    bloating the logs if the stale subnets are included.
    (Gitlab #2382)

* 619 [func] slawek

    Added the --db-tls-1-2-enabled flag (STORK_DATABASE_TLS_1_2_ENABLED
    environment variable) to allow lowering the minimum TLS version for
    database connections from 1.3 to 1.2.
    (Gitlab #2319)

* 618 [bug] slawek

    Fixed a hole that allowed pulling the same agent state many times
    concurrently, which could result in duplicating daemons.
    (Gitlab #583)

* 617 [build] piotrek

    Updated frontend dependencies including Angular 20 and PrimeNG 20.
    Development dependency Storybook was updated to version 10.2.
    (Gitlab #2297)

* 616 [bug] slawek

    Fixed a database migration failure for the application with no
    daemons.
    (Gitlab #2317)

Stork 2.4.0 released on 2026-02-25.

* 615 [bug] slawek

    Fixed a bug preventing deletion of an unauthorized machine or a
    machine without any detected daemons.
    (Gitlab #2295)

* 614 [func] slawek

    Added validation of the password policy to the user form.
    (Gitlab #2275)

* 613 [func] andrei

    The agent can now communicate to UNIX control sockets if they are
    configured by name only in Kea.
    (Gitlab #2166)

* 612 [ui] william, piotrek

    Show the Stork database ID in the text of links to subnets in Host
    Reservations list view.
    (Gitlab #2280)

* 611 [func] piotrek

    Refactored the filtering panels placed above various list views that
    support filtering. The new panels take less space and can be hidden
    with a toggle switch.
    (Gitlab #2197)

* 610 [func] slawek

    Added labels to display daemon links consistently.
    (Gitlab #2220)

* 609 [build] slawek

    Updated dependencies including the Go 1.25.7, Alpine 3.22, and
    several JavaScript, Python, Ruby and Go packages.
    (Gitlab #2240)

* 608 [bug] marcin

    Fixed setting the number of clients and rate in the DNS traffic
    simulator. Previously, these settings were ignored and the default
    values of 1 client, and the rate of 1 query per second were used.
    (Gitlab #2100)

* 607 [sec] slawek

    Enhanced security by setting the default minimum required TLS
    version to 1.3 for connections to the Stork server RestAPI,
    database, and Kea API.
    (Gitlab #2250)

* 606 [sec] slawek

    Fixed command injection vector attack in the agent installer script.
    (Gitlab #2251)

* 605 [func] slawek

    The daemons are no longer removed from the database if they are
    inactive. Added a button to delete them manually.
    (Gitlab #2095)

* 604 [sec] slawek

    Added validation of the password policy on the backend side.
    (Gitlab #2252)

* 603 [ui] slawek

    Dropped the application concept.
    (Gitlab #2193)

* 602 [func] william

    Added agent API for obtaining a snapshot of all leases from
    Kea. It is disabled by default and is not currently ready for
    production use. If you want to enable it and use it anyway (to
    test it and report problems), pass `--enable-lease-tracking` or set
    `STORK_AGENT_ENABLE_LEASE_TRACKING=1` when starting the agent.
    (Gitlab #2057)

* 601 [bug] marcin

    Corrected the bug in the subnet edit form resulting in
    displaying wrong input controls for specifying different
    subnet names for the subnet.
    (Gitlab #2184)

* 600 [func] marcin

    Added an option in the UI to force refreshing the zones list
    from the monitored DNS servers.
    (Gitlab #2201)

* 599 [func] slawek

    The commands to Kea are now sent over other control sockets if the
    first one is unavailable.
    (Gitlab #2223)

* 598 [bug] william

    Fix `state:declined` search for Kea 3.1.5 and newer. Kea 3.1.1
    through 3.1.4 will not work.  (Also updated Kea version to 3.1.4
    in demo and system tests.)
    (Gitlab #1993)

* 597 [bug] slawek

    Fixed database migration failure when the database server was
    Postgres 10.
    (Gitlab #2144)

* 596 [bug] piotrek

    Fixed a bug where filtering apps by text would have no effect if
    filter by app type was active at the same time.
    (Gitlab #2180)

* 595 [bug] slawek

    Fixed fetching and displaying Kea log targets.
    (Gitlab #2222)

* 594 [bug] marcin

    Fixed an issue with getting Kea configurations containing
    consecutive quotes from the database. It resulted in using
    invalid configuration strings (missing quotes) when trying
    to update Kea configurations.
    (Gitlab #2112)

* 593 [doc] marcin

    Updated the ARM to include PowerDNS-specific features. In
    particular: updated the security architecture description and
    the troubleshooting sections.
    (Gitlab #1972)

* 592 [func] marcin

    Optimized detection of the BIND 9 and PowerDNS servers in the Stork
    agent. It avoids parsing configuration files if they haven't changed
    since the last detection.
    (Gitlab #2200)

* 591 [bug] marcin

    Fixed an issue in the Stork agent which misinterpreted the keyword
    "any" in the BIND 9 listen-on configuration clause. Now, it tries
    to communicate with BIND 9 over the local loopback addresses when
    it finds this keyword.
    (Gitlab #2122)

* 590 [bug] marcin

    Corrected query param value when filtering zones by type and when
    the type uses old (master, slave) naming convention.
    (Gitlab #2186)

* 589 [func] marcin

    Added RRs filtering in the zone viewer.
    (Gitlab #2136)

* 588 [build] slawek

    Fixed instabilities in the demo by changing the way the interfaces
    are assigned to networks in the Docker Compose configuration.
    (Gitlab #2140)

Stork 2.3.2 released on 2025-12-10.

* 587 [func] piotrek

    Enabled tables sorting in Stork UI. Now most of the table views can
    be sorted by clicking on a column header.
    (Gitlab #1893)

* 586 [build] slawek

    Updated dependencies including the Go 1.25.5, Angular,
    Grafana (in demo) and several JavaScript, Python, Ruby and Go
    packages.
    (Gitlab #2148)

* 585 [bug] marcin

    Fixed error handling in two gRPC streaming calls, one for
    receiving zone contents from the agent, and another one
    for receiving BIND 9 configuration. The errors are now
    correctly interpreted in the Stork server.
    (Gitlab #2157)

* 584 [func] marcin

    Builtin DNS zones are no longer listed by default.
    (Gitlab #2118)

* 583 [bug] slawek

    Fixed a bug preventing Stork from reading Kea configuration with
    comments that included quotes. Added support for trailing commas
    in the Kea configuration files.
    (Gitlab #2134)

* 582 [bug] marcin

    Address a potential remote denial of monitoring in the Kea
    Prometheus exporter. The exporter could stop working after
    receiving statistics from Kea with malformed subnet, pool
    or prefix pool ID. In addition, the exporter could stop
    working after receiving pool-level statistic at the subnet
    level.
    (Gitlab #2155)

* 581 [func] slawek

    Refactored error logging to log error message and error stack trace
    in separate fields and ensure the error log entry is single-line.
    (Gitlab #1622)

* 580 [bug] lucaspetrino, slawek

    Fixed a problem that the Stork agent was not able to detect kea when
    the control agent binds to an IPv6 address.
    (Gitlab #2092)

* 579 [sec] piotrek

    Added HTTP security headers to all Stork server HTTP responses.
    The same headers were enabled in the demo and example nginx and
    Apache reverse proxy configurations.
    (Gitlab #2153)

* 578 [sec] piotrek

    Changed the way the Kea daemon version information is displayed
    in the UI. This prevents the possibility of an HTTP injection
    attack.
    (Gitlab #2152)

* 577 [func] marcin

    Implemented BIND 9 server configuration and rndc key files preview
    in the dialog boxes.
    (Gitlab #1634)

* 576 [func] ! slawek

    Support for monitoring Kea daemons directly without an intermediate
    Kea Control Agent (direct Kea API). Implemented communication via
    HTTP endpoint and sockets.
    (Gitlab #1835)

* 575 [bug] slawek

    Fixed non-exploitable SQL injection in the Stork tool command
    creating a database.
    (Gitlab #2137)

* 574 [bug] marcin

    Fix an issue with slow loading of the dialog box displaying
    the zone RRs. The issue was initially observed on Safari, with
    loading times reaching tens of seconds. However, it could also
    take several seconds on other browsers. The new solution uses
    a virtual scroller. It significantly improves the dialog box
    loading time on all browsers.
    (Gitlab #2096)

* 573 [func] piotrek

    Shared networks table will no longer display zero values in
    columns with Prefix Delegation statistics for IPv4 networks.
    (Gitlab #2104)

* 572 [func] marcin

    Limit the number of tokens in a single line of the PowerDNS
    configuration to 500. It prevents attempts to parse malformed
    configurations and excessive use of memory during parsing.
    (Gitlab #2131)

* 571 [bug] marcin

    Maximum size of the PowerDNS parser buffer is 16kB. The initial
    buffer size is 512B. It is aimed at reducing the memory usage
    during PowerDNS configuration parsing.
    (Gitlab #2132)

* 570 [bug] marcin

    Prevent potential panic while merging Kea configurations when
    saving updated configuration.
    (Gitlab #2130)

* 569 [bug] marcin

    Addressed an issue in the Stork server whereby the server could
    panic as a result of receiving and parsing an empty DNS RR
    from the monitored DNS server over AXFR.
    (Gitlab #2129)

* 568 [bug] slawek

    The host migrator verifies the Kea version now and produces a
    descriptive error if it is unsupported.
    (Gitlab #2034)

* 567 [bug] besole, slawek

    Fixed a bug preventing users from opening an edit form for a host
    reservation if it included any delegated prefix.
    (Gitlab #2038)

* 566 [bug] marcin

    Prevent ignoring errors while getting server and traffic statistics
    from the BIND 9 server.
    (Gitlab #2065)

* 565 [bug] marcin

    Improved error reporting when closing some files fails.
    (Gitlab #2064)

* 564 [func] marcin

    Enable showing mirror zones in the UI.
    (Gitlab #2072)

* 563 [bug] marcin

    Fix listing DNS servers in the traffic simulator. Previously,
    BIND 9 servers were not listed when other apps were authorized.
    Now, both BIND 9 and PowerDNS servers are correctly listed in
    the simulator.
    (Gitlab #2081)

Stork 2.3.1 released on 2025-10-15.

* 562 [func] piotrek

    Responsive UI was improved. Content overflow was minimized for
    smaller viewports.
    (Gitlab #1528)

* 561 [sec] slawek

    Updated Go to version 1.24.9 which fixes CVE-2025-58187.
    (Gitlab #2035)

* 560 [func] marcin

    BIND 9 configuration parser is used by the Stork agent during
    detection of BIND 9 instances. It is not user-visible change but
    it is explicitly noted here in case it introduces some issues with
    uncommon BIND 9 configurations.
    (Gitlab #1926)

* 559 [bug] slawek

    Fixed a bug in the statistic counting that produced enormous big or
    negative values or crashed due to division by zero.
    (Gitlab #1953)

* 558 [build] piotrek

    Updated frontend dependencies including Angular 19 and PrimeNG 19.
    Frontend code was refactored to support new Angular and PrimeNG
    versions.
    (Gitlab #1760)

* 557 [bug] marcin

    Fixed parsing "dyndb" BIND 9 configuration statement. Previously,
    BIND 9 configuration parsing failed on this statement causing
    issues with detecting BIND 9 servers.
    (Gitlab #1938)

* 556 [build] slawek

    Split Python requirements in separate files for each Python version.
    The Python requirement files are now generated dynamically if they
    do not already exist. This improves building, especially of the UI,
    on systems with old Python versions.
    (Gitlab #1505)

* 555 [func] marcin

    Improved performance of BIND 9 configuration parsing by the agent.
    Added support for annotating parts of the BIND 9 configuration to
    skip parsing them. These annotations are useful in large deployments
    when parsing the BIND 9 configuration file can take significant
    amount of time. Use //@stork:no-parse:scope and
    //@stork:no-parse:end to skip parsing selected part of the
    configuration file. Use //@stork:no-parse:global to skip parsing
    the rest of the configuration file following the annotation.
    (Gitlab #1912)

* 554 [ui] william

    Add drop-down menu to filter by app type (Kea, BIND9, PowerDNS) in
    the Services > Apps page.
    (Gitlab #1956)

* 553 [bug] marcin

    Fix collecting and exporting some of the BIND 9 statistics
    pertaining to zone transfers. Exporting new statistics to
    Prometheus: XfrReqDone, AXFRReqv4, AXFRReqv6, IXFRReqv4,
    IXFRReqv6.
    (Gitlab #1967)

* 552 [doc] marcin

    Restructured Stork ARM. Created new sections to cover DHCP and
    DNS-specific topics. Described the process of detecting Kea,
    BIND 9 and PowerDNS, and the configuration requirements for the
    DNS servers, so they can be monitored by Stork.
    (Gitlab #1844)

* 551 [sec] slawek

    Added a verification of the size of incoming requests to fix the DoS
    attack vector. Added a patch securing against an integer overflow
    bug in go-pg library (CVE-2024-44905).  This patch prevents
    potential vulnerabilities that could stem from this bug in the
    future.
    (Gitlab #1939, #1940)

* 550 [ui] marcin

    PowerDNS server name is displayed next to the version number
    on the machines page and the dashboard.
    (Gitlab #1973)

* 549 [build] marcin

    Improved detection of PowerDNS config file location. The agent
    tries to find the config file in typical locations. Added the
    command line argument (`--powerdns-path`) and environment variable
    (`STORK_AGENT_POWERDNS_CONFIG`) to specify custom PowerDNS config
    file location.
    (Gitlab #1930)

* 548 [build] yavorpeev

    Playwright initial configuration for UI testing plus test example
    (Gitlab #1224)

Stork 2.3.0 released on 2025-08-13.

* 547 [build] slawek

    Upgraded the Kea to version 3.1.0 and BIND 9 to version 9.20 in the
    demo.
    (Gitlab #1856)

* 546 [func] marcin

    Integrated PowerDNS server. Stork can now fetch and list zones
    configured on the PowerDNS servers, and show zone contents.
    (Gitlab #1751, #1753)

* 545 [func] piotrek

    Added a possibility to configure multiple groups for LDAP group
    mapping in the LDAP hook.
    (Gitlab #1845)

* 544 [bug] marcin

    Show RPZ tags next to the response policy zones in the zones list.
    The list can also be filtered by RPZ.
    (Gitlab #1805)

* 543 [bug] william

    Fixed issue where Stork would incorrectly report that lease
    persistence was disabled on a Kea server, when it was actually
    enabled and set to use the default memfile path.
    (Gitlab #667)

* 542 [func] slawek

    Display a utilization bar for out of pool addresses and delegated
    prefixes.
    (Gitlab #879)

* 541 [bug] slawek

    Fixed unexpected wiping out all shared network-related host
    reservations from the configuration file after modifying this shared
    network by UI form.
    (Gitlab #1866)

* 540 [ui] william

    Add a Clear button on the Monitoring > Events page which clears
    all of the events that Stork knows about.
    (Gitlab #1539)

* 539 [ui] william

    When viewing a subnet, shared network, or host reservation, the DHCP
    Options and DHCP Parameters boxes can now be expanded and collapsed.
    (Gitlab #1550)

* 538 [bug] marcin

    The stork-agent gracefully deals with the situation when the
    statistics-channel configuration in BIND 9 lacks the allow
    statement. It logs an error requesting that the allow statement
    is included in the configuration.
    (Gitlab #1908)

* 537 [bug] marcin

    Zone RRs are cached in the database for a viewed zone. It avoids
    repeated zone transfers (AXFR) when showing zone contents. The
    cached zone contents can be refreshed using zone transfer on
    demand by clicking a button in the UI.
    (Gitlab #1909)

* 536 [bug] marcin

    The number of distinct and builtin zones are displayed in the
    dashboard and DNS fetch status pages.
    (Gitlab #1786)

* 535 [bug] marcin

    Root zone is now properly fetched from the agent and stored in the
    database. Previously, fetching the zones from the agent failed
    when the DNS server configuration on the agent's machine included
    a root zone.
    (Gitlab #1870)

* 534 [func] slawek

    The host migrator reports now a missing Kea host_cmds hook as a
    daemon-related error.
    (Gitlab #1868)

* 533 [bug] slawek

    Fixed deadlocks in the database while detecting Kea HA services
    including backup servers. They were caused by infinitely
    appending the same backup server ID to one of the database
    tables.
    (Gitlab #1872)

* 532 [bug] marcin

    Fixed parsing BIND9 query-source, query-source-v6, notify-source
    notify-source-v6, and similar parameters.
    (Gitlab #1881)

* 531 [bug] marcin

    Fixed parsing of the BIND 9 configuration file containing dots in
    the configuration statement names.
    (Gitlab #1876)

* 530 [bug] slawek

    Fixed overriding the environment files when updating RPM packages.
    (Gitlab #1874)

Stork 2.2.0 released on 2025-06-11.

* 529 [doc] bscott

    Clarify compatibility with the Kea CB (Configuration Backend).
    (Gitlab #1813)

* 528 [doc] bscott, slawek

    Improve, update, and fix documentation for the LDAP hook.
    (Gitlab #1761)

* 527 [ui] marcin

    Better expose buttons for editing and deleting subnets, shared
    networks, hosts and global parameters.
    (Gitlab #1501)

* 526 [sec] slawek

    Fixed the security vulnerabilities reported by the security checkers
    and Github Dependabot.
    (Gitlab #1827)

* 525 [func] piotrek

    Table filtering user experience was improved. Buttons toggling
    filtering panels are now better visible and accessible on the left
    side of the panel. Reduced screen blinking when typing in the
    filtering inputs. Number inputs no longer accept a numeric zero
    filter value.
    (Gitlab #1593, #1596, #1597, #1608)

* 524 [bug] marcin

    Fixed formatting of error events emitted when Kea returns an
    HTTP error code in response to the control commands.
    (Gitlab #1625)

* 523 [func] slawek

    Added a new label with a shared network name to the metrics exported
    to Prometheus.
    (Gitlab #1723)

* 522 [func] slawek

    The address and delegated prefix pool statistics are now fetched
    from Kea. The UI displays utilization bars for the pools.
    (Gitlab #1363)

* 521 [func] slawek

    Added a dedicated Not Found page. It is displayed when any UI
    component does not handle a requested URL address.
    (Gitlab #1816)

* 520 [func] marcin

    Delete associated entities (i.e., zones, subnets, shared networks,
    host reservations) with the deleted machine.
    (Gitlab #1733)

* 519 [func] marcin

    Extended the zone viewer to display the zone resource records for
    a selected DNS server and view in the dialog.
    (Gitlab #1713, #1714)

* 518 [func] marcin

    Stork server supports setting evaluate-additional-classes and
    Kea client-classes parameters for Kea 2.7.4 and later.
    (Gitlab #1653)

* 517 [func] slawek

    The Stork agent's Prometheus endpoint exports new metrics related to
    lease assignments in address and prefix pools.
    (Gitlab #1153)

* 516 [func] piotrek

    Added a new "read-only" user group. Users assigned to this
    group have only read rights to the Stork data and REST API
    endpoints. Some UI components (e.g., buttons or forms) are
    disabled for read-only users.
    (Gitlab #157)

* 515 [func] slawek

    The Stork server can now migrate host reservations from Kea JSON
    configuration to the Kea hosts database.
    (Gitlab #800)

* 514 [func] piotrek

    Added DNS dashboard. The new dashboard is displayed below the DHCP
    dashboard. Users can control the dashboard's displayed/hidden
    state with the toggle buttons.
    (Gitlab #340)

* 513 [func] tomek, piotrek

    Zone Viewer UI was improved. Two new columns were added to the
    Zone list table: Serial and Zone Type. If Stork detects a serial
    mismatch across different servers or views, a red notification
    will be displayed to draw the user's attention.
    (Gitlab #1768)

* 512 [func] piotrek

    Zone viewer UI was improved. Some table column names were renamed
    to be more precise about the table contents. Filtering by ANY zone
    class was removed.
    (Gitlab #1774, #1778, #1780)

* 511 [build] slawek

    Updated Kea version to 2.7.8 in demo and system tests.
    (Gitlab #1792)

* 510 [func] marcin

    Eliminated issues with fetching large number of zones caused
    by concurrent access to the BIND 9 statistics channel.
    (Gitlab #1784)

* 509 [func] piotrek

    Improved Zone viewer UI to display a partial list of zones already
    fetched during the ongoing zone fetch task running in the
    background.
    (Gitlab #1743)

* 508 [func] piotrek

    BIND9 App view UI was improved. Some labels were renamed to be
    more precise about the displayed content. Clicking on Count of
    Configured Zones will lead to Zone viewer displaying BIND9 App
    zones.
    (Gitlab #1775, #1777)

* 507 [func] piotrek

    Stork responsive UI was improved. The top menu navbar will
    collapse earlier when the screen becomes too narrow to display all
    the menu contents.
    (Gitlab #1773)

* 506 [func] slawek

    Increased the number of visible rows per page in the JSON viewer
    to fit all top-level Kea configuration options on a single page.
    (Gitlab #1704)

* 505 [bug] marcin

    Fixed a bug whereby zones removed from the DNS servers remained
    stale in the Stork server database.
    (Gitlab #1769)

Stork 2.1.2 released on 2025-04-02.

* 504 [build] slawek

    Updated dependencies including the Go 1.24.1, Angular 18 and
    several JavaScript, Python, Ruby and Go packages.
    (Gitlab #1758)

* 503 [bug] slawek

    Fixed displaying a DHCP option value with an escaped comma.
    (Gitlab #1617)

* 502 [func] slawek

    The hex identifiers with non-printable bytes can now be displayed in
    text form.
    (Gitlab #1682)

* 501 [func] slawek

    Added server settings to specify the Grafana Dashboard IDs.
    (Gitlab #1720)

* 500 [doc] slawek

    Updated Stork installation instructions in the ARM to direct
    users to the Cloudsmith documentation for setting up the repository.
    (Gitlab #1719)

* 499 [func] marcin, piotrek

    Stork server now supports DNS zones filtering using new controls
    in the zone viewer.
    (Gitlab #1716, #1717)

* 498 [func] marcin, piotrek

    Implemented fetching the DNS zones from Stork agents to Stork
    server. Implemented new view in Stork UI which retrieves and
    displays all fetched DNS zones.
    (Gitlab #1669, #1711)

* 497 [func] marcin

    BIND9 tab now shows the query hit ratio for each view.
    (Gitlab #1675)

* 496 [build] marcin

    Added a PowerDNS docker container to the demo environment.
    (Gitlab #1710)

* 495 [build] tomek

    Updated docker files to use older syntax for port exporting. This
    improves compatibility with older Docker versions.
    (Gitlab #1748)

* 494 [doc] slawek

    Rephrased a config review checker report to recommend using
    'reservations-out-of-pool' option instead of the deprecated
    'out-of-pool' option.
    (Gitlab #1668)

* 493 [build] slawek

    Upgraded the Kea to version 2.7.6 in the demo.
    (Gitlab #1686)

* 492 [ui] bscott

    Added a search/filter to the "Subnet" drop-down-list in the
    "host" form used for DHCP Reservations.
    (Gitlab #1725)

Stork 2.1.1 released on 2025-02-05.

* 491 [bug] slawek

    Fixed a bug in the "install:*" commands that caused the overriding
    of attributes of the system directories on specific operating
    systems.
    (Gitlab #1614)

* 490 [func] marcin

    Implemented a DNS "zone inventory" in the Stork agent. It adds
    the capability for the Stork agent to gather a list of views
    and zones from BIND 9 on startup. This list is stored in the
    agent's memory but is not yet available to the Stork server.
    This change provides no new user-visible capabilities to the
    Stork agent, but lays the foundation for the zone viewer
    feature.
    (Gitlab #1647)

* 489 [doc] slawek, bscott

    Added an LDAP hook documentation.
    (Gitlab #1652)

* 488 [doc] sgoldlust

    Editorial and grammatical corrections in UI components.
    (Gitlab #1673)

* 487 [build] slawek

    Updated dependencies including the Go 1.23.5, and several
    JavaScript, Python, Ruby and Go packages.
    (Gitlab #1676)

* 486 [func] piotrek

    Reworked filtering in Machines list view. Filters are now unified
    with other Stork views that display tables and allow data filtering.
    It is possible to search for machines globally by keyword regardless
    of the authorization state.
    (Gitlab #1533)

* 485 [func] slawek

    The authentication methods provided by hooks are presented before
    the internal method on the login page.
    (Gitlab #1648)

* 484 [bug] slawek

    Fixed adding a host reservation with a hex identifier delimited by a
    dash.
    (Gitlab #1670)

* 483 [func] slawek

    Stork agent now retrieves the Basic Auth credentials from the Kea
    CA configuration file. It is no longer supported to provide the
    JSON file with a login and password to the Kea REST API. The agent
    selects credentials with a "stork" user name or prefix.
    If no user is found, it uses the first credentials entry.
    (Gitlab #1624)

* 482 [func] slawek

    Added an input to alter the subnet name.
    (Gitlab #1641)

* 481 [bug] marcin

    Enabled timeouts for HTTP client connecting to Kea. It should help
    to gracefully handle communication issues between Stork agents and
    Kea servers.
    (Gitlab #1467)

* 480 [func] piotrek

    The feature which informs about used Kea, BIND 9, and Stork versions
    was improved to download the metadata about current software
    releases from an online source. The user may disable this feature in
    settings so the built-in offline JSON file can be used as a metadata
    source instead.
    (Gitlab #1636)

* 479 [func] piotrek

    Anchors to Kea hooks documentation were improved to be automatically
    generated. This way the anchors will be always up-to-date with new
    Kea hooks.
    (Gitlab #1588)

* 478 [build] tomek

    The native packages now have better descriptions.
    (Gitlab #1618)

Stork 2.1.0 released on 2024-12-11.

* 477 [bug] slawek

    Fixed a bug in the LDAP hook that made connecting to the server over
    the LDAPS (TLS) protocol impossible. Thanks to Cameron Ditchfield
    for proposing a fix.
    (Gitlab #1488)

* 476 [func] slawek

    The subnet's user context is now displayed on the subnet page. The
    "subnet-name" property value of the context is also shown on the
    subnet list.
    (Gitlab #459)

* 475 [func] piotrek

    The "Software versions" view was updated with a list of small
    changes, such as corrected help tooltip text, adjusted notification
    message severity for development releases, and improved badge
    notification displayed in the top menu.
    (Gitlab #1571)

* 474 [build] slawek

    The demo now loads the LDAP hook and starts the OpenLDAP server.
    (Gitlab #1554)

* 473 [bug] tomek

    The Stork agent can now detect the default RNDC key of BIND 9.
    The parser code can now handle algorithm definitions both quoted and
    unquoted.
    (Gitlab #1590)

Stork 2.0.0 released on 2024-11-13.

* 472 [bug] marcin

    Fixed a problem with resetting the database schema to the initial
    version, using the stork-tool db-reset command, when some of the
    database users had no email assigned.
    (Gitlab #1583)

* 471 [perf] slawek

    Solved a problem with consuming abnormally much memory if the Stork
    server monitored multiple Kea servers that simultaneously managed
    thousands of shared networks.
    (Gitlab #1552)

* 470 [func] marcin

    Conditionally set ddns-use-conflict-resolution and
    ddns-conflict-resolution-mode, depending on the configured
    Kea version. Previously a user could set one of these
    parameters for the Kea versions that did not support them,
    causing configuration errors.
    (Gitlab #1536)

* 469 [bug] slawek

    Fixed a migration to downgrade a database version that failed if any
    host reservation was specified both in a configuration file and in a
    database.
    (Gitlab #1553)

* 468 [func] slawek

    Upgraded Grafana and Prometheus versions. Fixed a bug with fetching
    statistics from a single DHCPv6 daemon. Added Grafana links for IPv6
    subnets.
    (Gitlab #1322, #1529)

* 467 [build] slawek

    Build Stork DEB and RPM packages with GLIBC 2.31 to preserve
    compatibility with legacy operating systems.
    (Gitlab #1538)

* 466 [func] piotrek

    Implemented a new feature to inform about used Kea, Bind9
    and Stork versions. There is a new view where all found
    versions are summarized together with information about
    current ISC software releases.
    (Gitlab #222)

* 465 [bug] piotrek

    Fixed a bug where login was not possible using
    the LDAP authentication method.
    (Gitlab #1540)

* 464 [bug] slawek

    Fixed a ping request handling issue in the agent registration flow
    with the server token. It caused an error at the end of the
    registration attempt.
    (Gitlab #1491)

* 463 [func] slawek

    Added a possibility to force users to change a password. The default
    administrator must always change password when logging in for the
    first time.
    (Gitlab #1385)

* 462 [build] marcin

    Changes in DEB packages to use useradd instead of adduser command.
    The former is available by default on deb-based distributions but
    the latter isn't, causing potential issues with installing Stork
    on these systems.
    (Gitlab #1537)

* 461 [func] marcin

    Return errors reported by Kea to a Stork user unsuccessfully
    updating Kea configuration.
    (Gitlab #1535)

* 460 [func] slawek

    Refactored the application detection loop in the Stork agent to
    prevent continuous logging of the same detection errors. Removed the
    log message about successfully finding the BIND 9 configuration.
    Stork agent no longer logs the RNDC key status for BIND 9 statistics
    channel.
    (Gitlab #1422, #1388, #1384)

* 459 [func] marcin

    Stork passwords can contain space characters.
    (Gitlab #1532)

* 458 [func] marcin

    Stork server detects the directory with static UI files relative
    to the stork-server binary when rest-static-files-dir is
    not specified. It eliminates the need to specify this parameter
    when Stork server is installed in a custom directory.
    (Gitlab #1434)

* 457 [build] marcin

    Moved High Availability monitoring panel to the bottom of the
    Kea daemon tab. This change prevents browser scroller's
    position change when the HA status is updated.
    (Gitlab #1472)

* 456 [func] marcin

    Added possibility to set custom welcome message in the Stork
    login page.
    (Gitlab #1431)

Stork 1.19.0 released on 2024-10-02.

* 455 [func] marcin

    RPS statistics displayed with two fractional digits precision.
    (Gitlab #1510)

* 454 [build] andrei

    Stork now installs OpenRC service files on Alpine systems.
    (Gitlab #1457)

* 453 [build] slawek

    Updated dependencies including the Go 1.23.1, Angular 17.3.12,
    and several JavaScript, Python and Ruby packages.
    (Gitlab #1512)

* 452 [bug] slawek

    Fixed a problem with recognizing the wildcard IP address in the inet
    clause in the BIND9 configuration, preventing the Stork agent from
    establishing a connection to the named daemon.
    (Gitlab #1495)

* 451 [func] slawek

    Extended a form for editing global Kea configuration with support
    for altering the global DHCP options.
    (Gitlab #1447)

* 450 [bug] slawek

    Fixed the Kea and BIND 9 group names assigned to the user
    installed with the Stork agent package.
    (Gitlab #1506)

* 449 [bug] slawek

    Fixed a rare bug that caused a Stork server to crash when the Stork
    agent was able to detect the BIND 9 process, but it couldn't fetch
    its configuration due to insufficient rights.
    (Gitlab #1492)

* 448 [bug] marcin

    Restore missing links to the subnets in Grafana.
    (Gitlab #1489)

* 447 [bug] marcin

    Corrected command name for fetching DHCPv6 statistics. The wrong
    command was sent previously causing a failure to fetch this
    statistics.
    (Gitlab #1493)

* 446 [func] marcin

    Handle the case in Stork statistics presentation when the number
    of declined leases is lower than the number of assigned leases.
    In this case, Stork now estimates the number of leases with
    uncertain availability, and the number of free leases. These
    statistics are presented on the pie charts. It also eliminates
    negative lease statistics that were sometimes presented when the
    statistics returned by Kea were wrong.
    (Gitlab #1481)

* 445 [build] tomek

    Fixed a problem with BIND9 containers used in the demo. Some time
    around Aug 2024, the official BIND9 images switched from Debian
    to Alpine.
    (Gitlab #1494)

* 444 [func] marcin

    Implemented a form for editing selected global Kea configuration
    parameters.
    (Gitlab #1366)

* 443 [func] slawek

    Added a Kea checker to verify the Kea Lease Commands Hooks Library
    is loaded in the Kea DHCP daemon.
    (Gitlab #1456)

* 442 [doc] slawek

    Fixed a link in the docs to the script setting up the CloudSmith
    repository on Alpine operating systems.
    (Gitlab #1462)

* 441 [bug] slawek

    Fixed the built-in description of the hook packages. The environment
    variables were not substituted.
    (Gitlab #1470)

* 440 [func] piotrek

    Shared networks list view was refactored to be fully responsive.
    Filtering was reworked. Separate filters are now available
    in the shared networks table header.
    (Gitlab #1464)

* 439 [func] marcin

    Server assignments panel moved to the beginning of the
    subnet and shared network form. It promotes the natural
    flow of editing the subnets and shared networks because
    the assignments selection impacts the later parts of the
    forms.
    (Gitlab #1438)

* 438 [func] piotrek

    Stork UI was adjusted to be fully responsive. Now, it is
    usable on portable devices, e.g., smartphones and tablets.
    (Gitlab #1433)

Stork 1.18.0 released on 2024-08-07.

* 437 [build] slawek

    Changed the tool to build packages from "fpm" to "nfpm". This
    enabled automated build of Stork packages for Alpine Linux.
    (Gitlab #1114)

* 436 [build] slawek

    Changed the default Stork hook directory to be located outside
    '/var' to be compatible with strict Linux security policies.
    (Gitlab #1227)

* 435 [bug] slawek

    Added configurable timeouts for database read/write operations.
    These settings may be useful to avoid the read or write hangs when
    the server looses connectivity to the database.
    (Gitlab #1436)

* 434 [build] slawek

    Fixed the security vulnerabilities reported by the GitHub Dependabot
    and updated dependencies, including Go 1.22.5, PrimeNG 17.18.5, and
    several Python and Ruby packages.
    (Gitlab #1446)

* 433 [bug] slawek

    Fixed the permanent stopping of pullers on the temporary database
    failure.
    (Gitlab #1437)

* 432 [func] marcin

    Added global Kea parameters view accessible from the Kea daemon
    tab.
    (Gitlab #1449)

* 431 [func] marcin

    Display warning message when new machine requests registration.
    (Gitlab #1413)

* 430 [func] slawek

    Minor improvements in the Stork agent register command. Added a CLI
    flag to run the registration in non-interactive mode.
    (Gitlab #1427)

* 429 [doc] slawek

    Updated a section about supported operating systems.
    (Gitlab #1297)

* 428 [bug] slawek, marcin, andrei

    Prevented Stork tool from auto-discovering migration files. This
    feature has never been necessary, but it could raise an error if the
    Stork user can't access the searched directory.
    (Gitlab #1439)

* 427 [build] slawek

    Upgraded the Kea version in system tests to 2.7.0.
    (Gitlab #1350)

* 426 [func] piotrek

    Applied most recent PrimeNG theme Aura Blue. This updates
    Stork UI. Also dark/light mode support was added.
    (Gitlab #1379)

* 425 [bug] marcin

    Delete a subnet from shared network in Kea before deleting the
    subnet. It is a workaround for the Kea issue #3455. Before this
    change, a subnet could silently fail to delete from a Kea server
    when it belonged to a shared network.
    (Gitlab #1425)

* 424 [bug] piotrek

    Fixed a bug with displaying help tooltip in views like
    Machines list or High Availability section of Kea app view.
    The help tip was not displayed in proper location, or was
    not displayed at all.
    (Gitlab #1399)

* 423 [doc] slawek

    Described why Stork allocates so much virtual memory.
    (Gitlab #1389)

* 422 [func] slawek

    The Stork server's Prometheus endpoint exports new metrics, such as
    the number of total and assigned addresses and delegated prefixes.
    (Gitlab #1375)

* 421 [func] marcin

    Shared networks can be selectively deleted using the Stork UI.
    (Gitlab #1405)

* 420 [func] marcin

    Implemented a UI form for creating new shared networks.
    (Gitlab #1403)

* 419 [func] marcin

    Added new page displaying communication issues between the server
    and the monitored machines.
    (Gitlab #1316)

Stork 1.17.0 released on 2024-06-12.

* 418 [bug] slawek

    Added support for big numbers in the statistics introduced in Kea
    2.5.3. Added a new Kea checker to notify about degraded or missing
    capabilities to gather the statistics for the previous Kea versions.
    (Gitlab #1193)

* 417 [doc] tomek

    The security policy document is now available as a separate
    document.
    (Gitlab #1276)

* 416 [sec] marcin

    Added a new setting to disable registering new machines in the Stork
    server.
    (Gitlab #1339)

* 415 [build] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot
    and updated dependencies including Go 1.22.4, Angular 17.3.8,
    PrimeNG 17.17.0, GoSwagger v0.31.0, OpenAPI Generator 7.6.0 and
    several Python and Ruby packages.
    (Gitlab #1380)

* 414 [bug] slawek

    Fixed inconsistency between the utilization presented in the UI and
    returned by the metrics endpoint. The server's metrics endpoint no
    longer returns delayed statistics.
    (Gitlab #1214)

* 413 [func] piotrek

    Reworked filtering on hosts' reservations page. Separate filters
    are now available in the hosts' table header. Applied filters are
    stored in the session storage of the web browser.
    (Gitlab #1265)

* 412 [func] marcin

    Implemented a form for updating shared network parameters.
    (Gitlab #1370)

* 411 [bug] piotrek

    Fixed a bug in UI of the password change form.
    The problem was when user provided New password containing special
    characters e.g. +. Even though New password and Confirm password
    where identical, form validation was failing and user could not
    submit New password change form. Similar issues could be
    experienced when New user account was being created or existing user
    account being edited by an admin. The issue there was also fixed.
    (Gitlab #1275)

* 410 [func] slawek

    Refactored the IP reservation and host tables to associate the
    reservation data with particular daemons that store them. Fixed a
    bug causing duplication of the client class section on the host
    page.
    (Gitlab #1318)

* 409 [bug] slawek

    Fixed a bug that may cause a Stork server crash if the BIND 9
    process was detected but the Stork agent failed to fetch its data
    over RNDC protocol due to insufficient permissions or other
    connectivity problems.
    (Gitlab #1381)

* 408 [bug] slawek

    Fixed a server crash that occurred when a few commands were sent to
    Kea at once and some of them (but not all) failed. Stork incorrectly
    handled this case while generating an error event.
    (Gitlab #1394)

* 407 [func] slawek

    Added new labels for subnet metrics exported to Prometheus to always
    include subnet ID.
    (Gitlab #1323)

* 406 [func] slawek

    Added validation of the existing GRPC certificates before running
    the agent. This prevents the agent from starting if it is not able
    to establish a connection to the server.
    (Gitlab #1352)

* 405 [func] ! robin.berger, slawek

    Separated the bind user domain name (DN) from the root DN used to
    log in users.
    (Gitlab #1325)

* 404 [sec] slawek

    The server no longer reveals the correct agent token when the token
    specified in the ping call via REST API is invalid. Previously, this
    endpoint could be used to discover a valid agent token. However,
    the risk was minimal because it required hijacking the server token
    first.
    (Gitlab #1340)

* 403 [bug] slawek

    Fixed not showing the hostname-only reservations (reservations
    without assigned IP addresses) on the list while the filter was set.
    (Gitlab #1337)

* 402 [bug] slawek

    Fixed the scheme of the server URL in the installation script, which
    was always HTTP, even if the server was configured with SSL.
    (Gitlab #1342)

* 401 [build] marcin

    Upgraded storybook-addon-mock to version 5.0.0. Existing stories
    failed to run with the older version.
    (Gitlab #1359)

* 400 [bug] piotrek

    Fixed a bug in Stork UI with displaying help tooltips on smaller
    displays. Sometimes the header and part of the help tooltip was
    not visible. Now, the whole help tooltip is visible for all screen
    sizes.
    (Gitlab #1305)

* 399 [bug] slawek

    Fixed a problem with improper redirecting after login. If the
    non-logged user entered any subpage rather than the root page, it
    was stuck on the login page after signing in.
    (Gitlab #1355)

Stork 1.16.0 released on 2024-04-05.

* 398 [build] piotrek

    Updated dependencies including the Go 1.22.2, Angular 17.3.2,
    and several Python packages. Updated Alpine CI image to include
    new Go 1.22.2 package.
    (Gitlab #1353)

* 397 [func] piotrek

    Improved UI/UX when Machine is being authorized. This process may
    take some time, so for the time when this operation is in progress,
    machines table UI is greyed out. The same improvement was added
    when authorizing more than one machine at once.
    (Gitlab #1269)

* 396 [func] piotrek

    Added information about empty dataset to tables in views:
    Hosts list, Shared networks list, Subnets list, Users list.
    Now, whenever there is no data to be displayed, the feedback
    about that fact is shown.
    (Gitlab #1307)

* 395 [bug] piotrek

    Fixed a minor UI issue where a longer subnet prefix could break in
    two lines in the subnet bar. Now, the subnet bar should always be
    displayed in one line.
    (Gitlab #1299)

* 394 [build] slawek

    Improved the package installation scripts to avoid turning off the
    Stork systemD service on update.
    (Gitlab #1319)

* 393 [bug] slawek

    Stork now respects the minimum DUID length of 3 enforced by Kea
    2.3.8+ and does not query it for leases when too short DUID is
    specified in the lease search box.
    (Gitlab #1301)

* 392 [func] marcin

    High Availability status for a daemon now contains the state of
    all HA relationships. It facilitates monitoring the hub-and-spoke
    configuration recently implemented in Kea.
    (Gitlab #1274)

* 391 [bug] marcin

    Enabled some dead events for BIND 9 and added the events panel on
    the BIND9 app tab.
    (Gitlab #1303)

* 390 [doc] marcin

    Added reference to the ISC KB article describing how to generate
    the certificates and keys.
    (Gitlab #1341)

* 389 [bug] slawek

    Fixed unavailable Prometheus metrics endpoint of the Stork server in
    the demo environment. Use Stork server logger in the Prometheus
    metrics collector.
    (Gitlab #1289)

* 388 [func] slawek

    Stork now detects a given daemon's inconsistent or duplicated DHCP
    data in different host data sources and displays them as labels on
    the host list.
    (Gitlab #977)

* 387 [bug] slawek

    Fixed filtering global host reservations with a combination of other
    filters. Previously, global hosts were appended to the hosts
    returned by other filters. Now, a subset of global hosts matching
    other filters is returned.
    (Gitlab #1282)

* 386 [bug] slawek

    Fixed setting the application state puller interval. Its input box
    value was not used.
    (Gitlab #1258)

* 385 [func] marcin

    Show an alert in a prominent place about the connectivity issues
    between the Stork server and the monitored machines.
    (Gitlab #1222)

* 384 [build] marcin

    Enabled building Stork and the demo on Apple M3 chipset.
    (Gitlab #1321)

* 383 [bug] marcin

    Prevent a hang in the Stork server shutdown when there are
    open SSE connections.
    (Gitlab #1244)

Stork 1.15.1 released on 2024-03-27.

* 382 [sec] ! slawek

    Fixed CVE-2024-28872 vulnerability.
    (Gitlab #1328)

Stork 1.15.0 released on 2024-02-07.

* 381 [build] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot and
    updated dependencies including the Go 1.21.6, Angular 17, PrimeNG 17,
    OpenAPI Generator 7 and several Python and Ruby packages. Added a
    vulnerability scanner for Python dependencies.
    (Gitlab #1285)

* 380 [ui] andrei

    The help tip on the leases search page now shows a table of criteria that
    leases can be searched by for kea-dhcp4 and kea-dhcp6 respectively.
    (Gitlab #1150)

* 379 [build] tomek

    Fixed several smaller Python issues reported by CodeQL and other Python linters. The
    `gen_kea_config.py` tool used in demo now takes an optional `--seed` parameter that,
    if specified, will initiate the PRNG to given value. This allows to use repeat
    randomized test runs, if necessary.
    (Gitlab #1264)

* 378 [build] andrei

    Coverage reporting was enabled for unit tests in the LDAP hook project.
    (Gitlab #1174)

* 377 [bug] piotrek

    Fixed a bug where Apps list view applied old filtering
    without user's intention. Also fixed a bug where wrong
    Kea/Bind app name was displayed in breadcrumbs.
    (Gitlab #1267)

* 376 [build] andrei

    UI linters for unused variables and unused imports are now run with
    "rake lint:ui". Setting the FIX environment variable enables autofixing, but
    it only works with unused imports. The reported lint errors were fixed.
    (Gitlab #994)

* 375 [doc] andrei

    The command line tools required to install Stork packages via Cloudsmith are
    now documented in the ARM.
    (Gitlab #1147)

* 374 [func] marcin

    Subnets can be selectively deleted using the Stork UI.
    (Gitlab #1284)

* 373 [doc] slawek

    Documented changes provided in the CI docker images for particular tags.
    (#1209)

* 372 [func] marcin

    New subnets in Kea can be now created using the Stork UI.
    (Gitlab #1277)

* 371 [func] slawek

    Covered the application detection loop of the Stork agent with unit tests.
    (Gitlab #1163)

* 370 [bug] slawek

    Address and prefix counters are now approximated to one digit after decimal
    point instead of rounded down.
    (Gitlab #1256)

* 369 [perf] slawek

    Fixed a high memory usage while browsing the subnet and shared network
    lists.
    (Gitlab #1263)

* 368 [func] marcin

    Subnet edit form allows for moving a subnet between shared networks.
    (Gitlab #1271)

* 367 [func] piotrek

    Added a possibility to authorize more than one machine at once.
    User can select some machines and then authorize them with one click.
    Selection of all visible machines on the page is also possible.
    (Gitlab #1270)

* 366 [func] marcin

    Extended subnet edit form to allow pool-id specification.
    (Gitlab #1225)

* 365 [build] slawek

    Restored compatibility of the Stork hooks with Ubuntu 18.04 and Ubuntu
    20.04.
    (Gitlab #1254)

* 364 [bug] piotrek

    Fixed a bug in host reservation tab page where longer IPv6 address
    could overlap the reservation status information.
    Now, this tab is responsive and the overlap should not be visible
    no matter the screen width.
    (Gitlab #1260)

* 363 [sec] slawek

    Added the SHA256 digest to the RPM packages for compatibility with the FIPS
    mode of RedHat-like operating systems.
    (Gitlab #1171)

* 362 [bug] marcin

    Stork server enforces statistics updates in Kea after a subnet update.
    Applied small fixes in the subnet form validation.
    (Gitlab #1259)

* 361 [bug] piotrek

    Fixed a bug where after clicking the Home breadcrumb anchor, Home page
    was opened in a new tab. Now, it will open in the same tab.
    (Gitlab #1248)

* 360 [bug] piotrek

    Fixed a bug in hosts reservation filtering.
    Now, whenever new filter is applied, pagination is reset
    by default to the first page of the filtered results.
    (Gitlab #917)

* 359 [func] piotrek

    Improved Kea Apps tab view to be fully responsive and
    look good on all types of devices and screen resolutions.
    (Gitlab #1237)

* 358 [bug] slawek

    Fixed the simulator that stopped working due to missing explicitly provided
    dependency.
    (Gitlab #1257)

Stork 1.14.0 released on 2023-12-06.

* 357 [bug] piotrek

    Corrected wrong anchors to Kea hooks ARM docs in
    Kea application page.
    For Kea version >= 2.4 new std-ischooklib-* anchors are
    used.
    (Gitlab #915)

* 356 [doc] slawek

    Added the hook framework documentation.
    (Gitlab #779)

* 355 [bug] slawek

    Restored compatibility of the Stork binaries with Ubuntu 18.04 and Ubuntu
    20.04.
    (Gitlab #1201)

* 354 [sec] marcin

    Upgraded some UI and backend dependencies to remove critical
    vulnerabilities for Stork 1.14.0.
    (Gitlab #1233)

* 353 [bug] slawek

    Fixed issues with specifying the environment file location with the
    --use-env CLI flag. Removed unused --prometheus-bind9-exporter-interval CLI
    flag.
    (Gitlab #1219)

* 352 [build] slawek

    Enhanced the build system to recognize ARM64 architecture on the OpenBSD
    operating system.
    (Gitlab #1231)

* 351 [sec] slawek

    Disabled the TLS 1.0 and 1.1 protocols in the GRPC server of the Stork
    agent. The Stork server communicates with the Stork agent over TLS 1.3 by
    default.
    (Gitlab #1197)

* 350 [func] marcin

    Extended subnet form for specifying relay addresses.
    (Gitlab #1230)

* 349 [build] slawek

    Updated the simulator Python dependencies.
    (Gitlab #1166)

* 348 [func] marcin

    Added a button to manually trigger updating Kea configurations in the
    Stork database from the Kea servers.
    (Gitlab #1206)

* 347 [func] marcin

    Enabled subnet form with the pool management.
    (Gitlab #1208)

* 346 [func] marcin

    Extended the settings page with the ability to specify custom apps
    state puller and metrics collector intervals.
    (Gitlab #1210)

* 345 [doc] marcin

    Documented register command arguments in the stork-agent man file.
    (Gitlab #1158)

* 344 [bug] marcin

    Corrected allowed ranges for T1 Percent and T2 Percent parameters in
    the subnet edit form. Corrected initializing the Valid Lifetime
    parameter value in the subnet form.
    (Gitlab #1195)

* 343 [bug] marcin

    The agent recognizes a new alias output-options introduced in Kea 2.5
    logger configuration.
    (Gitlab #1198)

* 342 [build] slawek

    Changed the convention of preparing the ChangeLog file to avoid merge
    request conflicts.
    (Gitlab #1120)

* 341 [build] slawek

    Fixed the cross-compilation problem for 32-bit ARM architectures caused by
    invalid architecture labels.
    (Gitlab #1169)

Stork 1.13.0 released on 2023-10-11.

* 340 [build] slawek

    Added Rake and CI tasks to build, test, package, and upload the Stork
    hooks.
    (Gitlab #1178)

* 339 [build] marcin

    Downgraded PrimeNG to avoid the bug with dynamic tab menu. See PrimeNG
    issue #13609.
    (Gitlab #1176)

* 338 [func] slawek

    Support for a new hook naming convention. The server-specific hooks should
    use the "stork-server-" prefix (e.g., stork-server-ldap.so).
    (Gitlab #1180)

* 337 [bug] slawek

    The agent no longer includes the TLS credentials in the requests sent to
    the server. Including them caused TLS verification errors during agent
    re-registration.
    (Gitlab #1154)

* 336 [bug] slawek

    Fix displaying statistics of the IPv4 shared networks.
    (Gitlab #1135)

* 335 [func] marcin

    Implemented a form for updating selected subnet parameters.
    (Gitlab #957, #958)

* 334 [bug] slawek

    Fixed the minor filtration issues on hosts, subnets and shared networks
    pages.
    (Gitlab #1140)

* 333 [func] slawek

    Added support for BIND 9 running in the chroot mode.
    (Gitlab #974)

* 332 [func] slawek

    Added support for Postgres 15+. System tests now run on Postgres 16.
    Updated the docs to recommend granting all privileges on the public schema
    for the Stork user to avoid problems with some Postgres 15 (and above)
    installations.
    (Gitlab #1148)

* 331 [build] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot and
    updated dependencies including the Go 1.21, Angular 16, PrimeNG, GoSwagger,
    OpenAPI Generator and several Python and Ruby packages.
    (Gitlab #1142)

* 330 [bug] slawek

    Fixed the problem of missing issues count in the configuration review panel
    header when the number of issues was zero. It resulted in a confusing
    message suggesting that some issues were found.
    (Gitlab #1131, #1141)

* 329 [build] slawek

    Updated the dependency versions used in the CI.
    (Gitlab #689)

* 328 [bug] razvan

    Fix alignment of some UI components (spinner, help tip component).
    (Gitlab #1014)

* 327 [func] slawek

    Links to IPv6 shared networks on the dashboard.
    (Gitlab #1133)

* 326 [build] slawek

    Added support for building Stork components on the ARM architecture. Added
    support for an experimental cross-compilation for arbitrary platforms.
    (Gitlab #381, #472, #893, #1113)

* 325 [doc] slawek

    Removed the documentation section referring to the non-existing Alpine
    script on CloudSmith.
    (Gitlab #1137)

* 324 [func] slawek

    Added support for configuring the Stork server hooks.
    (Gitlab #638)

* 323 [build] razvan

    Updated Kea version to 2.4.0 in demo and system tests.
    (Gitlab #995)

Stork 1.12.0 released on 2023-08-02.

* 322 [func] slawek

    Added a configuration option to handle requests directed to URL
    subdirectory (instead of URL root). Included an example Apache configuration
    file.
    (Gitlab #1039)

* 321 [build] slawek

    Refactored and formatted to the Python codebase to reach the highest
    quality rate from the linter.
    (Gitlab #1044)

* 320 [bug] slawek

    Fixed a bug in the script installing the Stork agent using a server token.
    This bug caused installation errors due to wrong paths to the deployed
    packages. The script no longer requires all Stork agent package formats to
    be deployed in the Stork server, and it will use the available formats for
    the matching operating systems where the Stork agent is installed.
    (Gitlab #932)

* 319 [func] marcin

    Created shared network view in the WebUI that contains shared network
    details, including DHCP parameters and options.
    (Gitlab #1119)

* 318 [func] slawek

    Added a new checker to verify if the Kea Control Agent configuration
    includes the control sockets. Added a descriptive message about possibly
    missing control socket configuration of the Kea DHCP daemons.
    (Gitlab #1045)

* 317 [bug] slawek

    Fixed bug with detecting RNDC key if the -c flag is not used to set the
    config path in BIND 9.
    (Gitlab #1057)

* 316 [func] slawek

    Refactored the log messages produced on the Stork agent initialization to be
    more straightforward and user-friendly.
    (Gitlab #1056)

* 315 [bug] ! slawek

    Enabled gzip compression for all communication between the Stork server and
    agent. It fixes handling a big response of named statistics endpoint.
    Stork accepts payloads (i.e., responses from Kea and BIND 9 endpoints) up
    to 40MiB uncompressed size.
    (Gitlab #1059)

* 314 [bug] slawek

    Fixed a UI problem that caused the IPv6 subnet bars to be unreadable for
    long addresses.
    (Gitlab #1060)

* 313 [bug] slawek

    Fixed a rare crash occurring when the state puller schedules the config
    review for an existing daemon. Set the focus on the login page to the first
    input. Shrank the width of the lease user context viewer to its content.
    Fixed a problem with the DHCP identifier button's width.
    (Gitlab #1053)

* 312 [build] slawek

    Refactored mock file suffixes. The mocks no longer need to be manually
    registered in the Rake file.
    (Gitlab #1006)

* 311 [func] marcin

    Subnet view contains DHCP parameters and options.
    (Gitlab #953)

* 310 [func] marcin

    Filter host reservations by subnet ID.
    (Gitlab #1058)

* 309 [func] marcin

    A tab with the subnet details is opened after clicking on the subnet.
    (Gitlab #931)

* 308 [doc] tomek

    The Stork Developer's Guide is now a stand-alone document. You can
    build it using rake `build:devguide` command.
    (Gitlab #786)

* 307 [bug] marcin

    Fixed the simulator in Stork demo.
    (Gitlab #1054)

Stork 1.11.0 released on 2023-06-07.

* 306 [bug] slawek

    Fixed propagating database password to the session manager.
    (Gitlab #1018)

* 305 [bug] slawek

    Fixed a problem with improperly using the rndc command that prevented
    detecting BIND 9 daemons if the RNDC key was specified outside the default
    RNDC key file. Fixed a rare bug when the Stork server crashes if an error
    occurs on a particular stage of BIND 9 detection.
    (Gitlab #1031)

* 304 [bug] slawek

    Fixed a bug in handling the empty database host that caused user login
    failures in the UI. Fixed rejecting the database usernames containing a
    dash. Fixed printing of the error messages related to the database
    authentication problems.
    (Gitlab #1022)

* 303 [func] razvan

    The lease search page can now display the content of the lease user
    context.
    (Gitlab #999)

* 302 [bug] marcin

    Fixed a bug in the Stork server that resulted in temporarily holding wrong
    DHCP options for an edited host reservation. This problem occurred when
    different options were specified for different servers owning the same
    host reservation. In addition, fixed a similar bug in specifying different
    client classes for different servers.
    (Gitlab #1017)

* 301 [bug] slawek

    Stork resolves now the include statements in the Kea configuration with any
    file extension.
    (Gitlab #1036)

* 300 [bug] slawek

    Fixed a bug in one of the config review checkers that caused a server crash
    if the Kea configuration contained a subnet prefix with a zero mask.
    (Gitlab #1024)

* 299 [bug] marcin

    Fixed a bug in the Stork server that could sometimes cause a modification
    of the timestamps of various records in the database during the update.
    This bug is unlikely to have a real impact on the users.
    (Gitlab #1007)

Stork 1.10.0 released on 2023-04-05.

* 298 [func] marcin

    New and updated host reservations are instantly visible in Stork after
    submitting the form.
    (Gitlab #996)

* 297 [build] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot and
    updated dependencies including the Angular, PrimeNG, GoSwagger and
    OpenAPI Generator.
    (Gitlab #981)

* 296 [bug] slawek

    Fixed the path traversal vulnerability that allowed everyone to check the
    existence of any file on the filesystem.
    (Gitlab #987)

* 295 [bug] slawek

    Fixed fetching the authorization keys from BIND 9 configuration. The key
    value is visible only for super-administrators.
    (Gitlab #997)

* 294 [build] slawek

    Changed the executable paths configured in the default SystemD service
    files to absolute.
    (Gitlab #972)

* 293 [bug] slawek

    Fixed a problem whereby a user not assigned to any groups could not log out.
    (Gitlab #1004)

* 292 [func] slawek

    Added the configuration review checker to verify that the Stork Agent and
    Kea Control Agent communicate over TLS if the Kea Control Agent requires
    the HTTP credentials (i.e., Basic Auth).
    (Gitlab #945)

* 291 [build] slawek

    Upgrade the docker compose used in demo and system tests to V2 version.
    The V1 version is still supported for backward compatibility.
    (Gitlab #979)

* 290 [func] slawek

    Added support for connecting to the Postgres server over sockets. It allows
    securing the connection using the "trust" and "host" authentication modes.
    (Gitlab #858)

* 289 [bug] slawek

    Fixed ignoring URL segments in the Grafana base address.
    (Gitlab #980)

* 288 [bug] razvan

    The content of subnets column is now sorted.
    (Gitlab #855)

* 287 [func] slawek

    Added a human-readable representation of the event level in the dump
    package.
    (Gitlab #971)

* 286 [func] marcin

    Refactored the code pertaining to processing the Kea configuration in the
    Stork server. It introduces no new user-visible functionality, but the
    number of code changes is significant and thus noted in the ChangeLog.
    (Gitlab #942)

* 285 [bug] tomek

    BIND 9 detection code has been expanded and is now more robust. It now can
    also attempt to look at more default locations for config files, use
    named -V to discover built-in locations and also use STORK_AGENT_BIND9_CONFIG
    to explicitly tell where to look for a BIND9 config file. The detection
    process is also now more verbose. Enabling DEBUG logging level may
    help.
    (Gitlab #831)

* 284 [func] slawek

    The Prometheus exporter no longer attempts to communicate with
    non-configured Kea servers. It avoids producing repetitive error logs in
    the Kea Control Agent and the Stork Agent.
    (Gitlab #933)

* 283 [bug] slawek

    Fixed a problem with periodically showing the HA loading indicator when
    High Availability was not configured.
    (Gitlab #969)

* 282 [bug] slawek

    Fixed the problem with displaying subnet utilization bars on the shared
    network page. The bars for IA_NA and IA_PD were always shown, even when
    they had no corresponding subnet pools.
    (Gitlab #970)

* 281 [func] slawek

    Added a preliminary implementation of the hook framework.
    (Gitlab #779)

* 280 [func] slawek

    Implemented a new Kea configuration checker to detect if the subnet
    commands hook is simultaneously used with the configuration backend
    database and suggest replacing it with the configuration backend command
    hook.
    (Gitlab #940)

* 279 [func] slawek

    Added the Kea configuration checkers reporting when there are static
    reservations for all addresses or delegated prefixes in the pools.
    (Gitlab #941)

* 278 [func] slawek

    Added the configuration review checkers to detect common misconfigurations
    related to the HA multi-threading mode. The first checker suggests enabling
    the HA+MT if Kea uses multi-threading, and the second validates that HA
    peers use dedicated ports rather than Kea Control Agent's port when the
    dedicated listeners are enabled.
    (Gitlab #944)

Stork 1.9.0 released on 2023-02-01.

* 277 [bug] slawek

    Fixed a bug that prevented the machines from deleting.
    (Gitlab #928)

* 276 [func] razvan

    Added functionality for deleting users. A super-admin cannot remove
    its own account and the last super-admin user can not be removed.
    (Gitlab #117)

* 275 [bug] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot and
    updated some dependencies. Added some Rake tasks for updating the project
    dependencies. Upgraded the target JavaScript version of the
    output UI bundle to be ES2020 standard-compliant.
    (Gitlab #934)

* 274 [bug] slawek

    Fixed detecting changes in the subnets' configuration. Stork now recognizes
    modifications of the subnet's client class, address pools, and delegated
    prefix pools.
    (Gitlab #927)

* 273 [func] marcin

    DHCP option form automatically shows controls suitable for the selected
    standard option definition. Previously, a user had to know the option
    format and manually add option field controls.
    (Gitlab #937)

* 272 [func] tomek

    Stork agent, server and tool now have logging levels configurable using
    STORK_LOG_LEVEL environment variable. The allowed values are:
    DEBUG, INFO, WARN, ERROR.
    (Gitlab #870)

* 271 [bug] slawek

    Added a waiting indicator presented while loading the HA servers' statuses.
    Previously, an inappropriate message about missing HA configuration was
    displayed.
    (Gitlab #448)

* 270 [func] slawek

    Extended the UI to display the delegated prefix pools and their
    utilizations.
    (Gitlab #186)

* 269 [build] slawek

    Added missing comments for all exported functions and enabled a linter
    rule to make them mandatory.
    (Gitlab #906)

* 268 [func] slawek

    The subnet ID presents a value from the Kea configuration instead of
    the internal Stork database ID.
    (Gitlab #376)

* 267 [build] slawek

    Added govulncheck to the Stork build system, a tool to detect security
    vulnerabilities on the backend.
    (Gitlab #861)

* 266 [bug] slawek

    The events pertaining to the daemons and apps can be filtered by the
    machines running these daemons and apps. Previously, filtering by a
    specific machine or an app did not return some events related to daemons.
    (Gitlab #882)

* 265 [bug] slawek

    Fixed the database migration that interrupted the schema upgrade if the
    database contained any shared networks.
    (Gitlab #196)

* 264 [func] marcin

    Added configuration of the DHCPv4 siaddr, sname, and file fields in the
    Kea host reservations.
    (Gitlab #911)

* 263 [build] andrei

    Added the lint:shell rake task which calls shellcheck on all shell scripts.
    Added a CI step that calls this linter. Improved the shell scripts to
    appease the shellcheck warnings.
    (Gitlab #876)

* 262 [bug] slawek

    Removed duplicated statuses of daemons on the machine page when the
    machine runs multiple applications.
    (Gitlab #900)

* 261 [build] slawek

    Fixed the missing man pages for Stork programs installed by packages.
    (Gitlab #913)

Stork 1.8.0 released on 2022-12-07.

* 260 [build] slawek

    Improved the system dependencies detection. The build system searches now
    in PATH instead of relying on fixed paths.
    (Gitlab #821)

* 259 [func] slawek

    Upgraded Angular to version 14.2.10.
    (Gitlab #903)

* 258 [func] marcin

    Stork server emits an event when it is reloaded with the SIGHUP signal.
    (Gitlab #878)

* 257 [func] slawek

    The configuration review checkers generate the reports even if they find no
    issues. A user can see all checkers executed for a daemon.
    (Gitlab #816)

* 256 [func] marcin

    Client classes can be specified in the host reservation form.
    (Gitlab #884)

* 255 [func] slawek

    Extended Kea Prometheus exporter to handle counters with summarized lease
    statistics.
    (Gitlab #839)

* 254 [func] slawek

    Added a command line switch to the Stork programs to specify that they
    should read the environment variables from the environment files to
    configure. Previously, they could only use the environment files when
    started via systemd. By default, the environment files are located in
    /etc/stork. The new command line switch allows for reading the files from
    a custom location.
    (Gitlab #830)

* 253 [build] slawek

    Extended system tests of host reservations.
    (Gitlab #836)

* 252 [func] slawek

    Fixed a problem resetting pagination while browsing the resources (subnets,
    shared networks, machines, applications) pages.
    (Gitlab #881)

* 251 [func] andrei

    The Kea app page now shows the name of the hook libraries instead of their
    entire path. Each item can be clicked to reveal the full path. Additionally,
    a link to each hook's specific documentation is available inline.
    (Gitlab #142)

* 250 [build] slawek

    Upgraded go-related dependencies.
    (Gitlab #883)

* 249 [bug] andrei

    Added breadcrumbs to the events page.
    (Gitlab #541)

Stork 1.7.0 released on 2022-10-12.

* 248 [bug] slawek

    Fixed a bug continuously producing false disconnect and reconnect events
    when Kea used a host backend without support for listing (e.g., RADIUS).
    (Gitlab #817)

* 247 [bug] slawek

    Fixed a bug in the post-install hook when Stork was installed from the
    packages on Debian with busybox. The package hooks now treat SystemD as
    an optional dependency. The Stork user is joined to the Kea group by
    default. Added installation CI checks for all package types.
    (Gitlab #749, #860, #867, #869)

* 246 [func] marcin

    DHCP high availability state is included in the troubleshooting dump
    tarball.
    (Gitlab #819)

* 245 [func] marcin

    Stork server and agent reload upon receiving the SIGHUP signal.
    (Gitlab #703)

* 244 [bug] marcin

    Fixed a bug on the application page causing wrong daemon tab selection.
    (Gitlab #772)

* 243 [doc] marcin

    Described the configuration review usage in the ARM.
    (Gitlab #847)

* 242 [bug] marcin

    Fixed a bug in the Stork server causing stale HA services when the HA
    configuration has been updated in Kea. It could sometimes result in
    showing outdated HA status on the dashboard page.
    (Gitlab #818)

* 241 [build] slawek

    Integrated Storybook framework with the Stork build system for faster and
    easier UI development.
    (Gitlab #845)

* 240 [func] marcin

    Allow three levels of DHCP options encapsulation when a new host
    reservation is created or an existing host reservation is updated.
    Preliminary support for standard DHCP option definitions has been added.
    A few standard DHCPv6 option definitions have been defined in Stork,
    allowing to recognize option fields returned by the Kea servers
    accurately.
    (Gitlab #837)

Stork 1.6.0 released on 2022-09-07.

* 239 [build] slawek

    Upgraded Angular to version 14.2.0.
    (Gitlab #849)

* 238 [bug] slawek

    Prometheus exporter for BIND 9 sends the HTTP requests with an empty body.
    BIND 9.18 periodically rejects requests that include a body, causing errors
    in gathering the statistics.
    (Gitlab #798)

* 237 [func] slawek

    Added the possibility to enable or disable the configuration review
    checkers globally or only for selected daemons.
    (Gitlab #610)

* 236 [build] slawek

    Refactored the FreeBSD and OpenBSD support for building agent packages.
    (Gitlab #193)

* 235 [func] marcin

    Enable updating host reservations in Stork.
    (Gitlab #838)

* 234 [build] slawek

    Added scripts for building native APK packages with Stork Server and
    Stork Agent. They are prepared for Alpine 3.15.
    (Gitlab #736)

* 233 [func] slawek

    Added two Kea configuration checkers. The first one finds the overlapping
    subnets based on the subnet prefixes. The second checker validates the
    subnet prefixes.
    (Gitlab #763)

* 232 [func] marcin

    Display DHCP options in the host reservation view.
    (Gitlab #827)

* 231 [func] slawek

    Added a system test validating Stork upgrade to the most recent version
    using Cloudsmith repository.
    (Gitlab #746)

* 230 [bug] slawek

    Fixed a problem with running the demo by shell script on macOS.
    (Gitlab #824)

* 229 [bug] slawek

    Corrected a bug in the host puller, causing the Stork Server not to notice
    an update in the reserved hostnames in Kea configuration when neither an
    IP address nor DHCP identifier has been changed.
    (Gitlab #814)

* 228 [build] marcin

    Migrated to PrimeFlex 3.0.1.
    (Gitlab #731)

Stork 1.5.0 released on 2022-07-13.

* 227 [bug] slawek

    Fixed the security vulnerabilities reported by the Github Dependabot.
    (Gitlab #805)

* 226 [func] slawek

    Added a shell script to run the demo only with docker-compose. The users
    can try the Stork with minimal effort.
    (Gitlab #761)

* 225 [func] marcin

    Added multiple enhancements in the form for creating new host
    reservations. The form now checks if the specified IP addresses belong
    to the selected subnet. The maximum size of the DHCP identifier is
    limited to 40 hexadecimal digits. Host reservations list can be refreshed
    with a button above the list.
    (Gitlab #728)

* 224 [doc] marcin

    Documented specification of the DHCP options with host reservations and
    how to delete a host reservation.
    (Gitlab #794)

* 223 [bug] slawek

    Fixed lease utilization statistics calculations for the HA pairs. The
    statistics of the assigned addresses and delegated prefixes are no longer
    doubled. Only the active server's leases are counted.
    (Gitlab #710)

* 222 [build] slawek

    Introduced golang 1.18 and upgraded go-related dependencies.
    (Gitlab #788)

* 221 [func] marcin

    Added an ability to specify DHCP options in the host reservations.
    (Gitlab #725)

* 220 [func] marcin

    Enabled deleting host reservations from the Kea servers running host_cmds
    hook library.
    (Gitlab #785)

* 219 [func] slawek

    Refactored the system tests framework to use Docker instead of LXD. The
    tests are more straightforward, readable, stable, faster, and require less
    disk space.
    (Gitlab #709)

* 218 [bug] slawek

    Ruby dependencies and their structure are now explicitly specified to
    ensure that identical versions are used in all environments to avoid
    problems with incompatible packages.
    (Gitlab #781)

* 217 [bug] slawek

    Changed the permissions of the systemD service files used in DEB and RPM
    packages. They are now more restricted and don't produce the writable
    warning.
    (Gitlab #783)

* 216 [bug] slawek

    Fixed non-visible navbar menus on small resolutions.
    (Gitlab #698)

* 215 [doc] slawek

    Changed the bikesheding font color to black, i.e. the same as all "normal"
    text, to unify with other projects' documentation styles. This has best
    contrast and is way less distracting than it used to be.
    (Gitlab #782)

* 214 [bug] marcin

    Fixed Stork binaries build date injection. Before this fix, the binaries
    reported unset build date.
    (Gitlab #744)

* 213 [bug] marcin

    Fixed broken password strength indicators.
    (Gitlab #740)

Stork 1.4.0 released on 2022-06-01.

* 212 [bug] slawek

    Corrected a bug, which resulted in returning a null value instead of a
    list of events in a machine dump tarball.
    (Gitlab #743)

* 211 [bug] slawek

    The Stork server no longer sends statistics queries to the Kea
    servers not using the stat_cmds hooks library. Sending such
    queries caused unnecessary commands processing by the Kea
    servers and excessive error logs in Stork.
    (Gitlab #742)

* 210 [bug] slawek

    Fixed the rake tasks that ran the database in a Docker container but were
    connecting to the database on localhost.
    (Gitlab #733)

* 209 [func] slawek

    Log a warning message when no monitored application is detected.
    (Gitlab #713)

Stork 1.3.0 released on 2022-05-11.

* 208 [doc] marcin

    Added "Creating Host Reservations" section in the ARM.
    (Gitlab #729)

* 207 [func] slawek

    Refactored the Rakefile responsible for running the Stork demo. The demo
    builds faster, uses the Docker layer caching, and produces smaller images.
    (Gitlab #709)

* 206 [bug] marcin

    Disable escaping special characters in the machine dumps. It improves
    the dumps' readability.
    (Gitlab #665)

* 205 [func] marcin

    It is now possible to create host reservations in Kea using a
    form on the host reservations page.
    (Gitlab #717, #720)

* 204 [build] kpfleming

    Enable automatic Stork services restart with systemd on failure.
    (Gitlab #721)

* 203 [doc] sgoldlust

    Editorial and grammatical corrections in docs, logs, and code comments.
    (Gitlab #718)

* 202 [func] slawek

    Refactored the Rakefile responsible for building, installing, and testing
    Stork. It results in changes to the usage of some rake tasks and the
    specification of their arguments.
    (Gitlab #709)

Stork 1.2.0 released on 2022-03-02.

* 201 [bug] slawek

    Prevent issues with parsing and storing large Kea
    configurations in the Stork database
    (Gitlab #682)

* 200 [bug] marcin

    stork-tool db-create command creates the pgcrypto extension.
    (Gitlab #701)

* 199 [build] marcin

    Updated Angular to version 13.2.2 and PrimeNG to version 13.1.0.
    (Gitlab #690)

Stork 1.1.0 released on 2022-02-02.

* 198 [bug] slawek

    Removed the underline on hover the Stork logo on the login page.
    (Gitlab #669)

* 197 [bug] slawek

    Fix the utilization calculations for address and delegated
    prefix statistics returned by the Kea DHCP servers. Stork
    corrects the calculations by taking into account the
    out-of-pool reservations that are not returned by the
    DHCP servers in the statistics.
    (Gitlab #560)

* 196 [func] marcin

    Improved Stork Server performance while it gathers host reservations
    from the Kea servers. The server only updates the host reservations
    in its database when it detects at least one change in the gathered
    reservations. Moreover, it runs Kea configuration reviews only when
    it detects at least one host reservation change.
    (Gitlab #681)

* 195 [bug] marcin

    Renamed --token command line flag of the stork-agent to --server-token.
    (Gitlab #625)

* 194 [func] marcin

    Display Kea and Bind access points in the app tab.
    (Gitlab #586)

* 193 [doc] sgoldust
    Stork documentation review.
    (Gitlab #646)

* 192 [func] slawek

    Support for the large statistic values. It handles
    address/NA/PD counters for IPv6 subnets, large shared
    networks, and globals. It fixed the problem when these
    counters exceeded the int64 range. Prepared the Stork
    for large statistic values from Kea.
    (Gitlab #670)

* 191 [func] marcin

    stork-tool facilitates db-create and db-password-gen commands
    to conveniently create PostgreSQL database for the Stork Server.
    (Gitlab #620)

* 190 [func] slawek

    Added a flag to the Stork Agent to disable collecting
    per subnet stats from Kea. It allows limiting data shared
    with Prometheus/Grafana.
    (Gitlab #614)

* 189 [func] marcin

    Various DHCP client identifiers (e.g. flex-id, circuit-id) can
    be displayed in a textual format and toggled between this and
    the hexadecimal format. It is now also possible to search host
    reservations by an identifier using the textual format.
    (Gitlab #639)

* 188 [bug] slawek

    Fixed the UI overlapping when subnet utilization is greater than 100%.
    It improves the usability of the dashboard until the utilization
    problems are finally resolved.
    (Gitlab #560)

* 187 [func] marcin

    Config reviews are scheduled automatically after getting updated
    host reservations via the host_cmds hooks library.
    (Gitlab #680)

* 186 [func] slawek

    Implemented the support for Kea and Kea CA configuration
    with comments. Stork (Server or Agent) can parse the JSONs
    with C-Style single-line and block comments, and single-line
    comments started with hash.
    (Gitlab #264)

* 185 [build] marcin

    Upgraded go-pg package from version 9 to version 10.
    (Gitlab #678)

* 184 [func] marcin

    Implemented new Kea configuration checkers. The first one
    verifies if there are any empty shared networks or networks
    with a single subnet. The second one verifies if there are
    subnets containing no pools and no host reservations. The
    third one verifies if there are subnets containing only out
    of the pool addresses and delegated prefixes, in which case
    the out-of-pool host reservation mode can be enabled.
    (Gitlab #672)

* 183 [build] marcin

    Stork now uses golang 1.17 and protoc-gen-go 1.26.
    (Gitlab #652)

* 182 [bug] marcin

    Fixed a bug in the host reservation database model. The bug caused
    issues with updating a host reservation when it contained no IP
    addresses.
    (Gitlab #677)

* 181 [bug] marcin

    Corrected an issue in the database migrations which caused the
    Stork 1.0.0 server to fail to start when the database contained
    host reservations.
    (Gitlab #676)

Stork 1.0.0 released on 2021-12-08.

* 180 [doc] tomek

    Prometheus and Grafana alerting mechanisms are described briefly.
    (Gitlab #600)

* 179 [build] slawek

    Renamed Stork Agent configuration variable STORK_AGENT_ADDRESS
    to STORK_AGENT_HOST. This change requires modifications in the
    existing agent.env files.
    (Gitlab #641)

* 178 [doc] slawek

    Extended the comments in the files with environment variables.
    Unified them with the man pages.
    (Gitlab #632)

* 177 [bug] slawek

    Stork calculates properly the subnet, shared network,
    and global utilizations. Fixed the problem with showing
    more used addresses than available.
    (Gitlab #560)

* 176 [doc] slawek

    Added the troubleshooting section in the documentation.
    It contains some hints on how to resolve the agent-related
    issues.
    (Gitlab #475)

* 175 [doc] slawek

    Renamed STORK_ENABLE_METRICS server environment variable
    to STORK_SERVER_ENABLE_METRICS.
    (Gitlab #621)

* 174 [bug] slawek

    Ensured that the agent registration over IPv6 works correctly
    excluding link-local scope.
    (Gitlab #447)

* 173 [build] marcin

    Upgraded UI to use Angular and Primeng 13.
    (Gitlab #606)

* 172 [bug] marcin

    Fixed a bug in the Stork server, which caused stale subnets,
    hosts, and shared networks after reconfiguring a monitored
    Kea server.
    (Gitlab #473)

* 171 [func] slawek

    Dump machine configuration to file. After pressing the button
    in the UI, all data related to a specific machine (database entries,
    configurations, logs) are packed into a single tarball. Next,
    they can be easily shared with technical support (e.g. as an
    email attachment).
    (Gitlab #43)

* 170 [func] marcin

    Kea configuration review can now be requested from the Kea
    daemon tab in the UI. In addition, the server automatically
    re-reviews the configurations whenever new configuration
    checkers are available in the new Stork releases.
    (Gitlab #609)

* 169 [func] marcin

    Server database connection can be protected with TLS.
    (Gitlab #403)

Stork 0.22.0 released on 2021-11-05.

* 168 [func] slawek

    The Stork Agent support for the Basic Authentication introduced
    in Kea 1.9.0. User can define the credentials used to
    establish connection with Kea CA.
    (Gitlab #347)

* 167 [func] slawek

    The Stork Server has now the ability to export metrics to
    Prometheus. It reports the machine states and pool utilization.
    (Gitlab #576)

* 166 [bug] slawek

    Fixed the problem with too many log messages about
    updating a machine state. Stork doesn't report that
    a machine was updated anymore.
    (Gitlab #595)

* 165 [func] slawek

    The Stork Agent reports the metrics to Prometheus with the
    subnet prefix instead of sequential ID if the subnet_cmds
    is installed.
    (Gitlab #574)

* 164 [func] marcin

    Implemented Kea configuration review mechanism. It runs checks
    on the Kea server configurations, and displays found issues in
    the Kea daemon tabs.
    (Gitlab #461)

* 163 [func] marcin

    Implemented host_cmds_presence configuration checker. It
    verifies if the host_cmds hooks library is loaded when hosts
    backends are used.
    (Gitlab #601)

* 162 [build] andrei

    Rebuilt CI image to upgrade openssl and renew certificate
    following the LetsEncrypt root certificate expiration on
    the 30th of September 2021. The CI image now also has the psql
    client preinstalled.
    (Gitlab #596)

Stork 0.21.0 released on 2021-10-06.

* 161 [func] slawek

    The Stork Agent now supports communication with Kea over TLS.
    It automatically detects if the Kea Control Agent is configured
    to use TLS.
    (Gitlab #527)

* 160 [build] slawek

    Fix failed pipeline issues - bump CentOS version and related
    packages, change some unit tests to avoid crashes in CI
    environment.
    (Gitlab #552)

* 159 [bug] slawek

    Eliminated memory leaks from the Stork Web UI.
    (Gitlab #105)

Stork 0.20.0 released on 2021-09-08.

* 158 [build] marcin

    Corrected issues with the nginx-server.conf, an example Nginx
    configuration file providing the reverse proxy setup for Stork.
    The proxy now correctly forwards calls to download the Stork
    Agent installation script. The updated configuration also
    allows for accurately determining the Stork server URL while
    generating the downloaded script.
    (Gitlab #557)

* 157 [func] godfryd, slawek

    Added cert-import command to stork-tool. This allows
    importing CA key and cert, and server key and cert.
    (Gitlab #570)

* 156 [build] marcin
    Running unit tests no longer requires specifying a password
    explicitly. Renamed database connection specific environment
    variables in the stork-tool.
    (Gitlab #555)

* 155 [func] slawek

    Added resolving the include statement in Kea configuration when
    an agent is detecting applications.
    (Gitlab #564)

* 154 [bug] slawek

    Prevent agent re-registration after its restart.
    (Gitlab #528 and #558)

* 153 [bug] slawek

    Corrected an issue with fetching Stork events from the
    databases running on PostgreSQL 10. Also, the Stork
    server requires PostgreSQL version 10 or later.
    (Gitlab #571)

* 152 [build] marcin
    Resolved an issue with building Stork packages in Docker on
    the MacOS.
    (Gitlab #490)

* 151 [func] slawek

    Obfuscate sensitive Kea configuration parts displayed using
    JSON viewer.
    (Gitlab #561)

Stork 0.19.0 released on 2021-08-11.

* 150 [bug] godfryd

    Fixed reading STORK_AGENT_PROMETHEUS_KEA_EXPORTER_ADDRESS
    and STORK_AGENT_PROMETHEUS_BIND9_EXPORTER_ADDRESS environment
    variables in Stork Agent.
    (Gitlab #559)

* 149 [func] godfryd

    Upgraded Angular and PrimeNG to version 12.x.
    (Gitlab #405)

Stork 0.18.0 released on 2021-06-02.

* 148 [func] godfryd

    Added including Grafana dashboard JSON files to RPM
    and deb packages.
    (Gitlab #544)

* 147 [func] godfryd

    Added system tests for collecting statistics from
    various versions of Kea app.
    (Gitlab #439)

* 146 [func] marcin

    Added new tab displaying selected host reservation's details.
    The tab includes the information about the allocated leases
    for the reservation, e.g. if the reservation is in use by the
    client owning the reservation or there is a conflict (the lease
    is allocated to a different client). It also indicates whether
    the matching lease is declined, expired or there are no matching
    leases.
    (Gitlab #530)

* 145 [func] godfryd

    Refactored stork-db-migrate tool to stork-tool and added
    commands for certificates management.
    (Gitlab #515)

* 144 [func] slawek

    Added Kea daemon configuration preview in JSON format.
    (Gitlab #531)

* 143 [bug] ymartin-ovh

    Fixed honoring the listen-only flags in Stork Agent.
    (Gitlab #536)

* 142 [func] marcin

    Updated Stork demo to expose new features: leases search,
    Kea database backends and files locations.
    (Gitlab #542)

* 141 [func] godfryd

    Fixed and improved detecting various versions of BIND 9.
    (Gitlab #474)

Stork 0.17.0 released on 2021-05-07.

* 140 [func] godfryd

    Added displaying number of unauthorized machines on machines
    page in select button.
    (Gitlab #492)

* 139 [func] marcin

    New information presented in the Kea tab includes
    locations of a lease file, forensic logging file and the
    information about database backends used by the particular
    Kea instance.
    (Gitlab #299)

* 138 [func] marcin

    Implemented declined leases search.
    (Gitlab #510)

* 137 [func] godfryd

    Added system tests for new agent registration.
    (Gitlab #507)

Stork 0.16.0 released on 2021-04-07.

* 136 [func] marcin

    Implemented Leases Search.
    (Gitlab #509)

* 135 [func] godfryd

    Added Grafana dashboard for DHCPv6. Enabled generating
    DHCPv6 traffic in Stork Simulator. Adjusted Stork demo
    to handle DHCPv6 traffic.
    (Gitlab #176)

* 134 [bug] godfryd

    Fixed getting host address for listening in agent.
    (Gitlab #504)

Stork 0.15.0 released on 2021-03-03.

* 133 [doc] andrei

    Spell checks
    (Gitlab #497)

* 132 [doc] sgoldlust

    Updates to the Stork ARM.
    (Gitlab #476)

* 131 [ui] tomek

    Added tooltips for the Grafana links on the dashboard and
    subnets view.
    (Gitlab #470)

* 130 [func] marcin

    Added a dialog box in the UI to rename apps.
    (Gitlab #477)

* 129 [doc] godfryd, marcin

    Documented secure communication channel between the Stork Server
    and the agents in the ARM. The new agent installation and
    registration methods were described.
    (Gitlab #486)

* 128 [func] godfryd, marcin

    Updated Stork demo setup to use new machines registration methods.
    Machines automatically request registration using the agent token
    method. Their registration can be approved in the machines view.
    (Gitlab #485)

* 127 [func] godfryd, tomek, marcin

    Secured agent-server channel part 3. Implemented agent deployment
    using script downloaded from the server. The script installs
    deb/rpm packages with stork agent. Then the script registers
    current machine in the server performing key and certs
    exchange. Enabled TLS to gRPC traffic between agent and server
    using certs that are set up during agent registration. Added
    instruction on machines page how to install an agent. Added UI for
    presenting and regenerating server token.
    (Gitlab #483)

* 126 [func] godfryd

    This is the second part of secured agent-server channel
    implementation. Added code for registering a machine in the server
    and performing key and certs exchange but it is not used fully
    yet. Added server-token and agent-token based agent
    authorizations. Added REST API for presenting and regenerating
    server token, but it is not used in UI yet. Updated content of
    reference agent.env agent config file.
    (Gitlab #481)

* 125 [func] marcin

    Assign friendly names to the apps monitored in Stork. The apps'
    names are auto-generated using the following scheme:
    [app-type]@[machine-address]%[app-unique-id], e.g.,
    kea@machine1.example.org%123. The [app-unique-id] is not appended
    to the name of the first first app of the given type on the
    particular machine. Thus, the name can be kea@machine1.example.org.
    The auto-generated apps' names are presented in the Web UI instead
    of the previously used app ID. The names are not yet editable by a
    user.
    (Gitlab #458)

* 124 [func] godfryd

    The first part of secured agent-server channel implementation.
    Added generating root CA and server keys and certs,
    and server token generation during server startup.
    (Gitlab #479)

* 123 [bug] marcin

    Corrected an issue with refreshing the events list on the page
    displaying the machine information. Previously, when switched
    to a different tab, the events list could remain stale.
    (Gitlab #463)

* 122 [func] godfryd

    Migrated command line processing in agent from jessevdk/go-flags
    to urfave/cli/v2. Thanks to this it is possible to define commands
    in command line. Previously only switches were possible in command
    line. This is a preparation for new agent command: register.
    (Gitlab #468)

Stork 0.14.0 released on 2020-12-09.

* 121 [func] marcin

    Events received over SSE and presented on various Stork pages are
    now filtered and only the events appropriate for the current view
    are shown. Prior to this change all events were always shown.
    (Gitlab #429)

* 120 [func] marcin

    When Stork server pulls updated Kea configurations it detects those
    configurations that did not change since last update using a fast
    hashing algorithm. In case when there was no configuration change
    for a daemon, Stork skips processing subnets and/or hosts within
    this configuration. This improves efficiency of the configuration
    pull and update. In addition, when configuration change is detected,
    an event is displayed informing about such change in the web UI.
    (Gitlab #460)

* 119 [doc] tomek

    Prometheus and Grafana integration is now documented. Also, updated
    requirements section pointing out that stat_cmds hook is needed for
    Stork to show Kea statistics correctly.
    (Gitlab #433, #451)

* 118 [bug] marcin

    Prevent an issue whereby Stork server would attempt to fetch updated
    machine state while the request to add this machine is still being
    processed. This used to cause data conflict errors in the logs and
    network congestion.
    (Gitlab #446)

* 117 [build] marcin

    Upgraded Go from 1.13.5 to 1.15.5 and golangcilint from 1.21.0 to
    1.33.0.
    (Gitlab #457)

* 116 [perf] marcin

    Improved performance of connecting large Kea installation with many
    subnets to Stork. Adding subnets to the database is now much more
    efficient as it avoids extensive subnet lookups. Instead it uses
    indexing techniques.
    (Gitlab #421)

Stork 0.13.0 released on 2020-11-06.

* 115 [func] marcin

    Improved presentation of the HA server scopes. Added a help
    tip describing expected HA scopes in various cases.
    (Gitlab #387)

* 114 [bug] godfryd

    The links on the dashboard to subnets and shared networks have been
    adjusted so they take into account DHCP version. This way subnets and
    shared network pages automatically set filtering by protocol version
    based on parameters provided in URL.
    (Gitlab #389)

* 113 [bug] godfryd

    Fixed handling renamed statistics from Kea. In Kea 1.8 some
    of the statistics have been renamed, e.g. total-addresses
    to total-addresses. Now Stork supports both of the cases.
    (Gitlab #413)

* 112 [bug] godfryd

    Fixed handling situation when IP address of Kea Control Agent has
    changed. Till now Stork was not able to detect this and was still
    communicating to the old address. Now it checks if address has
    changed and updates it in the database.
    (Gitlab #409)

* 111 [bug] marcin

    Corrected presentation of the HA state in the dashboard and
    the HA status panel in cases when HA is enabled for a server
    but the HA state information was not fetched yet. In such
    cases a spinner icon and the 'fetching...' text is now
    presented.
    (Gitlab #277)

* 110 [bug] marcin

    The rake build_agent task now supports building the agent
    using wget versions older than 1.19. Prior to this change,
    the agent build was failing on Debian 9.
    (Gitlab #423)

* 109 [doc] tomek

    Updated Prerequisites section. We now have a single list of
    supported systems.
    (Gitlab #431)

* 108 [test] tomek, marcin

    Corrected and extended existing boilerplate WebUI unit tests.
    (Gitlab #164)

* 107 [bug] godfryd

    Fixed problem of adding Kea with 4500 subnets. Now messages
    with Kea configuration sent from Stork Agent to Stork Server
    are compressed so it is possible to sent huge configurations.
    Added new Kea instance to Stork demo with 7000 subnets.
    (Gitlab #398)

* 106 [doc] godfryd

    Added documentation for Stork system tests. The documentation
    describes how to setup environment for running test tests,
    how to run them and how to develop them.
    (Gitlab #427)

Stork 0.12.0 released on 2020-10-14.

* 105 [func] godfryd

    Added a new page with events table that allows filtering and
    paging events. Improved event tables on dashboard, machines and
    applications pages. Enabling and disabling monitoring now
    generates events.
    (Gitlab #380)

* 104 [bug] matthijs

    Stork was unable to parse inet_spec if there were multiple addresses
    in the 'allow' clause.  Also fix the same bug for 'keys'.
    (Gitlab #411)

* 103 [func] godfryd

    Introduced breadcrumb that shows current location in Stork
    web application.
    (Gitlab #337)

* 102 [func] tomek

    The stork-db-migrate tool can now migrate up and down to specific
    schema versions. The SQL tracing now works and can be used to
    export SQL schema to external file.
    (Gitlab #366)

Stork 0.11.0 released on 2020-09-04.

* 101 [func] godfryd

    Merged Stork DHCP Traffic Simulator and Stork DNS Traffic
    Simulator into one web application called Stork Environment
    Simulator. Added there capabilities for adding all present
    machines in demo setup and ability to stop and start Stork Agents,
    Kea and BIND 9 daemons. This allows simulation of communication
    issues between applications, Stork Agents and Stork Server.
    (Gitlab #380)

* 101 [func] marcin

    Restrict log viewer's access to the remote files. The log viewer
    can only access log files belonging to the monitored application.
    (Gitlab #348)

* 100 [func] godfryd

    Improved user experience of updating machine address/port.
    Improved visual aspects. Added refreshing state from the machine
    after changing the address.
    (Gitlab #283)

* 99 [func] godfryd

    The DHCP dashboard now is presenting only monitored daemons.
    The daemons that have monitoring switched off are not visible
    in the dashboard.
    (Gitlab #365)

* 98 [bug] marcin

    Corrected an issue causing false errors about broken communication
    with the monitored Kea application after the application was
    brought back online.
    (Gitlab #384)

* 97 [bug] godfryd

    Improved layout of various tables that they are displayed correctly
    on smaller screens. Fixed address of the machine that is displayed
    in the tables (previous it was always showing 127.0.0.1).
    (Gitlab #295)

* 96 [doc] matthijs

    Add documentation on monitoring the BIND 9 application.
    (Gitlab #382)

* 95 [func] godfryd

    Fixed presenting an application status on a machine tab
    with BIND 9 application. Previously it was always red/inactive.
    Now it is presented the same way as it is for Kea app: status
    per each daemon of an app.
    (Gitlab #379)

* 94 [bug] marcin

    Fixed an issue whereby the user was unable to login to Stork
    when database password contained upper case letters. In addition,
    passwords with spaces and quotes are now also supported.
    (Gitlab #361)

* 93 [func] marcin

    Login credentials are passed in the message body rather than as
    query parameters. In addition, the user information is obfuscated
    when db tracing is enabled.
    (Gitlab #375)

Stork 0.10.0 released on 2020-08-13.

* 92 [func] godfryd

    Improved presenting application status on machines page. Now,
    instead of summary app status, there are presented statuses for
    each daemon of given application.
    (Gitlab #297, #282)

* 91 [doc] tomek

    Update man pages and installation instructions.
    (Gitlab #202, #266, #307)

* 90 [ui] tomek

    Clarified machines page, added tooltips. Updated color scheme
    to improve readability of wide tables.
    (Gitlab #112, #293)

* 90 [bug] marcin

    Fixed an issue with refreshing log displayed within the log viewer.
    The issue was triggered by the periodic updates of the information
    about monitored apps. As a result of the updates the log file
    identifiers were changing which resulted in an error message
    informing that the viewed file no longer exists.
    (Gitlab #364)

* 89 [func] godfryd

    Changed md5 to blowfish as algorithm in hash function used to store
    password in PostgreSQL database.
    (Gitlab #356)

* 88 [bug] godfryd

    Fixed upgrading RPM agent and server packages. There was a problem
    of re-adding stork-agent and stork-server users that already exist
    in case of upgrade.
    (Gitlab #334)

* 87 [doc] marcin

    Described Kea log viewer in the ARM.
    (Gitlab #349)

* 86 [func] tmark

    Added tool tip to RPS columns on DHCP dashboard.
    (Gitlab #363)

* 85 [bug] marcin

    Fixed regression in the log viewer functionality which removed links
    to the log files on the Kea app pages. In addition, improved
    error message presentation on the log viewer pages.
    (Gitlab #359)

* 84 [func] godfryd

    Added stop/start monitoring button to better control which services
    are monitored. Communication failures now generate events that are
    recorded in the events system. Machine view now shows events.
    (Gitlab #324, #339)

* 83 [func] tmark

    Added RPS (Response Per Second) statistics to DHCP Dashboard
    (Gitlab #252)

* 82 [func] marcin

    Viewing the tail of the remote log files is enabled in the UI.
    (Gitlab #344)

* 81 [func] matthijs

    Add more query details to BIND 9 exporter and Grafana dashboard:
    queries by duration, which transport protocol is used, packet sizes.
    (Gitlab #63)

* 80 [func] marcin

    List of loggers used by Kea server is fetched and displayed in the
    Kea application tab.
    (Gitlab #342)

* 79 [ui] vicky, tomek, marcin

    Added explicit link to DHCP dashboard.
    (Gitlab #280)

* 78 [bug] godfryd

    Fixed crashes when empty requests were sent to ReST API endpoints
    for users and machines.
    (Gitlab #310, #311, #312)

Stork 0.9.0 released on 2020-07-01.

* 77 [bug] matthijs

    BIND 9 process collector would not be created if named process was
    started after Stork Agent.
    (Gitlab #325)

* 76 [func] marcin

    Pool utilization in the Stork dashboard is shown with a progress bar.
    (Gitlab #235)

* 75 [bug] matthijs

    Bind exporter did not unregister all Prometheus collectors on
    shutdown.
    (Gitlab #326)

* 74 [bug] marcin

    Fixed a security problem whereby an unlogged user had access to some
    restricted pages. If the unlogged user tries to access a restricted
    page, the user is redirected to the login page. If the user tries
    to access a page without proper privileges, the HTTP 403 page is
    displayed.
    (Gitlab #119)

* 73 [func] marcin

    Monitor communication issues between Stork and the applications.
    If there is a communication problem with any app it is highlighted
    via appropriate icon and a text that describes the problem. The
    server logs were adjusted to indicate if the communication issue
    is new or has been occurring for a longer period of time.
    (Gitlab #305)

* 72 [func] tomek

    Implemented version reporting in agent and server.
    (Gitlab #265)

Stork 0.8.0 released on 2020-06-10.

* 71 [bug] godfryd

    Prevent Stork Agent crashes encountered when unknown statistics
    was returned by Kea.
    (Gitlab #316)

* 70 [func] matthijs

    Implemented Bind exporter and embedded it in Stork Agent.
    It is based on bind_exporter:
    https://github.com/prometheus-community/bind_exporter
    (Gitlab #218)

* 69 [func] godfryd

    Implemented basic events mechanism. The events pertaining to
    machines, apps, daemons, subnets and other entities are displayed
    on the dashboard page. The server-sent events (SSE) mechanism is
    used by the browser to refresh the list of events.
    (Gitlab #275)

* 68 [func] marcin

    Display last failure detected by High Availability for a daemon.
    (Gitlab #308)

* 67 [func] marcin

    Hostname reservations are now fetched from Kea servers and displayed
    in the UI. It is also possible to filter hosts by hostname
    reservations.
    (Gitlab #303)

* 66 [bug] marcin

    Corrected a bug which caused presenting duplicated subnets when
    the subnets where filtered by text. This issue occurred when
    multiple pools belonging to a subnet were matched by the
    filtering text.
    (Gitlab #245)

* 65 [func] marcin

    Extended High Availability information is displayed for Kea
    versions 1.7.8 and later.
    (Gitlab #276)

* 64 [func] godfryd

    Changed the syntax for search expressions (`is:<flags>` and
    `not:<flag>`). E.g. `is:global` should be used instead of just
    `global`.
    (Gitlab #267)

* 63 [func] tmark

    Added --listen-prometheus-only and --listen-stork-only command line
    flags to stork-agent.
    (Gitlab #213)

Stork 0.7.0 released on 2020-05-08.

* 62 [func] marcin

    Global host reservations in Kea are shown in the UI.
    (Gitlab #263)

* 61 [func] godfryd

    Implemented global search. It allows for looking across different
    entity types.
    (Gitlab #256)

* 60 [func] marcin

    HA state is presented in the dashboard.
    (Gitlab #251)

* 59 [func] marcin

    The list of hosts now includes a tag indicating if the host
    has been specified in the Kea configuration file or a host
    database. In addition, a bug has been fixed which caused some
    hosts to be associated with more then one Kea app, even when
    only one of them actually had them configured.
    (Gitlab #246)

* 58 [func] godfryd

    Improved presenting Kea daemons on Kea app page. There have
    been added links to subnet, shared network and host reservations
    pages with filtering set to given app id.
    (Gitlab #241)

* 57 [bug] marcin

    Fixed a bug in the HA service detection when new Kea app was
    being added. The visible side effect of this bug was the lack
    of the link to the remote server app in the HA status view
    in the UI.
    (Gitlab #240)

* 56 [func] godfryd

    Added links to Grafana. Added web page for managing global
    settings.
    (Gitlab #231)

* 55 [bug] godfryd

    Fixed starting Stork server: now if password to database
    is set to empty it does not ask for password in terminal.
    It asks only when the STORK_DATABASE_PASSWORD environment
    variable does not exist.
    (Gitlab #203)

* 54 [func] marcin

    Improved Kea High Availability status monitoring. The status is
    cached in the database and thus it is available even if the
    HA partners are offline. The presented status now includes
    connectivity status between Stork and the Kea servers, the
    time of the last failover event and others.
    (Gitlab #226)

* 53 [func] godfryd

    Added a dashboard presenting DHCP and DNS overview.
    (Gitlab #226)

* 52 [func] godfryd

    Added links to BIND 9 manual and Kea manual in Help menu.
    (Gitlab #221)

* 51 [bug] matthijs

    Added querying named stats from Bind 9 apps periodically.
    (Gitlab #211)

Stork 0.6.0 released on 2020-04-03.

* 50 [bug] marcin

    Corrected a bug which caused unexpected deletion of the
    host reservations fetched from the Kea configuration
    files.
    (Gitlab #225)

* 49 [func] matthijs

    Updated Prometheus & Grafana in the demo installation with BIND 9.

    Implemented BIND 9 exporter in Go and embedded it in Stork
    Agent for showing Cache Hit Ratio.

    Implemented DNS traffic simulator as web app for the demo
    installation. Internally it runs a single query with dig, or
    starts flamethrower (a DNS performance tool) for selected server
    with indicated parameters.
    (Gitlab #10)

* 48 [doc] marcin, sgoldlust

    Documented the use of Host Reservations in Stork ARM.
    (Gitlab #223)

* 47 [func] marcin

    Stork server periodically fetches host reservations from the Kea
    instances having host_cmds hooks library loaded.
    (Gitlab #214)

* 46 [func] marcin

    Host reservations are listed and the UI. It is possible to filter
    reservations by reserved IP address or host identifier value.
    (Gitlab #210)

* 45 [func] matthijs

    Retrieve some cache statistics from named and show Cache Hit
    Ratio on the dashboard.
    (Gitlab #64)

* 44 [func] godfryd

    Added possibility to run Stork server without Nginx or Apache,
    ie. static files can be served by Stork server. Still it is
    possible to run Stork server behind Nginx or Apache which
    will do reverse proxy or serve static files.
    (Gitlab #200)

* 43 [func] marcin

    Implemented data model for IP reservations and detection of IP
    reservations specified within a Kea configuration file. Detected
    reservations are not yet used in the UI.
    (Gitlab #188, #206)

* 42 [func] godfryd

    Prepared scripts for building native RPM and deb packages
    with Stork server and Stork agent (total 4 packages).
    They are prepared for Ubuntu 18.04 and CentOS 8.
    (Gitlab #187)

* 41 [func] godfryd

    Added settings in Stork. They are stored in database, in setting
    table. No UI for settings yet.
    (Gitlab #169)

* 40 [func] godfryd

    Exposed access to API docs and ARM docs in new Help menu.
    (Gitlab #199)

* 39 [func] matthijs

    Update the data model such that applications can have multiple
    access points.  Parse named.conf to detect both "control"
    and "statistics" access point.
    (Gitlab #170)

Stork 0.5.0 released on 2020-03-06.

* 38 [doc] tomek

    Updated Stork ARM with regards to networks view, installation
    instructions and Java, Docker dependencies.
    (Gitlab #163, #183)

* 37 [bug] marcin

    Improved shared network detection mechanism to take into account
    the family of the subnets belonging to the shared network. This
    prevents the issue whereby two IPv4 and IPv6 subnets belonging
    to separate shared networks having the same name would be shown
    as belonging to the same shared network in the UI.
    (Gitlab #180)

* 36 [func] godfryd

    Added presenting IP addresses utilization within subnets and
    subnet statistics, e.g. a number of assigned addresses, in the UI
    (subnets and shared networks pages). Statistics are fetched
    from the monitored Kea apps periodically and can be manually
    refreshed in the UI.
    (Gitlab #178, #185)

* 35 [func] marcin

    Corrected a bug in the Stork server which caused failures when
    parsing prefix delegation pools from the Kea configurations.
    The Server subsequently refused to monitor the Kea apps including
    prefix delegation pools.
    (Gitlab #179)

* 34 [func] godfryd

    Added support for Prometheus & Grafana in the demo installation.
    Added preconfigured Prometheus & Grafana containers to
    docker-compose. Added Kea and BIND 9 Prometheus exporters.

    Implementated Kea exporter in Go and embedded it in Stork Agent.
    It is based on kea_exporter in python:
    https://github.com/mweinelt/kea-exporter

    Implemented DHCP simulator as web app for the demo installation.
    Internally it starts perfdhcp for selected subnet with indicated
    parameters.
    (Gitlab #167)

* 33 [func] marcin

    New data model is now used by the server to hold the information
    about the subnets and shared networks. There is no visible change
    to the UI yet. This change mostly affects how the data is stored
    in the database.
    (Gitlab #172)

* 32 [func] marcin

    Created data model for shared networks, subnets and pools and
    implemented mechanism to match configurations of Kea apps with
    these structures in the database. This mechanism is not yet used
    by the server when adding new apps via the UI.
    (Gitlab #165)

* 31 [func] godfryd

    Added querying lease stats from Kea apps periodically.
    Stats are not yet presented in the UI.
    (Gitlab #166)

* 30 [func] marcin

    Created data model for services and implemented a mechanism to
    to automatically associate a new Kea application with a High
    Availability service when the application is configured to use
    High Availability. This mechanism is not yet used by the server
    when the Kea application is added via the UI. The usage of
    this mechanism will be added in the future tickets.
    (Gitlab #137)

* 29 [func] godfryd

    Added initial support for DHCP shared networks. They are presented
    on dedicated page. Subnets page now is also presenting subnets
    that belong to shared networks.
    (Gitlab #151)

Stork 0.4.0 released on 2020-02-05.

* 28 [doc] tomek

    Subnets inspection is now documented.
    (Gitlab #149)

* 27 [func] matthijs

    Show more status information for named: up time, last reloaded,
    number of zones.
    (Gitlab #140)

* 26 [func] godfryd

    Added initial support for DHCP subnets. They are presented
    on dedicated page and on apps' pages. For now only these subnets
    are listed which do not belong to shared networks.
    (Gitlab #47)

* 25 [func] matthijs

    Improve getting configuration of the BIND 9 application.
    Stork now retrieves the control address and port from
    named.conf, as well as the rndc key, and uses this to interact
    with the named daemon.
    (Gitlab #130)

* 24 [bug] godfryd

    Apps are now deleted while the machine is being deleted.
    (Gitlab #123)

Stork 0.3.0 released on 2020-01-10.

* 23 [func] godfryd

    Added presenting number of all and misbehaving applications
    on the dashboard page. If there are no applications added yet,
    the dashboard redirects to the list of connected machines.
    (Gitlab #120)

* 22 [doc] marcin

    Updated Stork ARM. Added documentation of the High Availability
    status monitoring with Kea. Added new sections describing
    applications management.
    (Gitlab #122)

* 21 [func] godfryd

    Added new Rake tasks to build and start two containers
    with Kea instances running as High Availability partners.
    (Gitlab #126)

* 20 [func] matthijs

    Add BIND 9 application to Stork.  Detects running BIND 9
    application by looking for named process.  Uses rndc to retrieve
    version information.
    (Gitlab #106)

* 19 [func] marcin

    Kea High Availability status is presented on the Kea application
    page.
    (Gitlab #110)

* 18 [func] marcin

    Logged user can now change his/her password. Also, users can be
    associated with one of the two default permission groups: super-admin
    and admin. The former can manage users' accounts. The latter is not
    allowed to manage other users' accounts.
    (Gitlab #97)

* 17 [func] marcin

    Implemented a mechanism by which it is possible to send a command
    from the Stork server to Kea via Stork Agent and Kea Control
    Agent.
    (Gitlab #109)

Stork 0.2.0 released on 2019-12-04.

* 16 [bug] marcin

    Fixed an issue with closing a tab on the user management page.
    (Gitlab #100)

* 15 [doc] tomek

    Users and machines management is now documented in the Stork ARM.
    (Gitlab #99)

* 14 [doc] sgoldlust

    Introduced new Stork logo in the documentation.
    (Gitlab #95)

* 13 [build] tomek

    Extended the build system to be able to run on MacOS. Also updated
    installation instructions regarding how to build and run Stork
    natively.
    (Gitlab #87)

* 12 [func] marcin

    Enabled creation and editing of Stork user accounts in the UI.
    (Gitlab #25)

* 11 [func] marcin

    Stork server automatically migrates the database schema to the latest
    version upon startup.
    (Gitlab #33)

Stork 0.1.0 released on 2019-11-06.

* 10 [doc] marcin

    Updated ARM with a description how to sign in to the system using the
    default administrator account.
    (Gitlab #84)

* 9 [doc] tomek

    Initial ARM version added.
    (Gitlab #27)

* 8 [func] marcin

    Enabled sign-in/sign-out mechanism with HTTP sessions based on
    cookies. The default admin account has been created with default
    credentials.
    (Gitlab #22)

* 7 [func] godfryd

    Added initial implementation of the page which allows for adding new
    machines and listing them. The missing part of this implementation is
    the actual storage of the machines in the database. In addition, the
    agent has been extended to return a state of the machine.
    (Gitlab #23)

* 6 [func] godfryd

    Added initial implementation of Stork Agent. Implemented basic
    communication between Stork Agent and Stork Server using gRPC
    (Server initiates connection to Agent).
    (Gitlab #26)

* 5 [func] marcin

    Added stork-db-migrate tool to be used for migrating the database
    schema between versions and returning the current schema version
    number. Also, added basic schema with SQL tables holding system
    users and session information.
    (Gitlab #20)

* 4 [doc] tomek

    Added several text files: AUTHORS (lists project authors and
    contributors), ChangeLog.md (contains all new user visible changes)
    and CONTRIBUTING.md (Contributor's guide, explains how to get your
    patches accepted in Stork project in a seamless and easy way.
    (Gitlab #17)

* 3 [func] godfryd

    Added Swagger-based API for defining ReST API to Stork server.
    Added initial Web UI based on Angular and PrimeNG. Added Rakefile
    for building whole solution. Removed gin-gonic dependency.
    (Gitlab #19)

* 2 [build] godfryd

    Added initial framework for backend, using go and gin-gonic.
    (Gitlab #missing)

* 1 [func] franek

    Added initial proposal for Grafana dashboard.
    (Gitlab #6)


For complete code revision history, see
    http://gitlab.isc.org/isc-projects/stork

LEGEND
* [bug]   General bug fix.  This is generally a backward compatible change,
          unless it's deemed to be impossible or very hard to keep
          compatibility to fix the bug.
* [build] Compilation and installation infrastructure change.
* [doc]   Update to documentation. This shouldn't change run time behavior.
* [func]  New feature.  In some cases this may be a backward incompatible
          change, which would require a bump of major version.
* [sec]   Security hole fix. This is no different than a general bug
          fix except that it will be handled as confidential and will cause
          security patch releases.
* [perf]  Performance related change.
* [ui]    User Interface change.

Header syntax:

[Leading asterisk] [Entry number] [Category] [Incompatibility mark (optional)] [Author]

The header components are delimited by a single space.

The backward incompatible or operational change is indicating by the
exclamation mark (!).
