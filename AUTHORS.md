# Stork authors and contributors

Primary developers:

- Marcin Siodelski (maintainer, database, server, agent, UI, config management,
                    config review, Kea, BIND 9, PowerDNS, DNS zone viewer, zone
                    transfer monitoring)
- Sławek Figiel (maintainer, database, server, agent, UI, hooks, LDAP, system tests,
                 registration, config migration, config review, Prometheus,
                 Kea statistics, Kea config backend)
- Piotrek Zadroga (maintainer, UI, responsive UI, version reporting, DNS zone viewer,
                   read-only user role, OIDC)
- William Leuschner (maintainer, UI, lease tracking)

Active developers:

- Tomek Mrugalski (documentation, testing, Kea, project management)
- Vicky Risk (product management, marketing)
- Włodek Wencel (QA, release engineering)
- Andrei Pavel (CI, release engineering, UI)
- Marcin Godzina (QA, release engineering)
- Suzanne Goldlust (documentation)
- Tomek Sawka (QA, release engineering)

Primary area of work mentioned in parentheses. The list is in
roughly chronological order.

Former developers:

- Razvan Becheriu (database, server, UI)
- Thomas Markwalder (Kea)
- Matthijs Mekking (BIND 9, Prometheus)
- Michał Nowikowski (maintainer, server, agent, UI, Prometheus, release engineering)
- Yavor Peev (QA)

We have received the following contributions:

- Franek Górski
  - 2019-09: Grafana template
- Yannick Martin (OVHCloud)
  - 2021-05: Fix for Stork agent not honoring the listen-only flags
- Kevin Fleming
  - 2022-03: Automatic Stork services restart on failure
- Mark Tinberg (University of Wisconsin-Madison)
  - 2024-02: Enhanced the package installation scripts
- Robin Berger
  - 2024-03: Separated DN used in various contexts in the LDAP hook.
- Benjamin Solenthaler
  - 2025-11: Fix for editing host reservation with an IPv6 prefix.
- Lucas Petrino
  - 2025-11: Fix for monitor Kea listening on IPv6 address.
- Phillip Jaenke
  - 2026-05: Fix the management of a Stork system user in the Alpine package.
- Jack Rickett (McDonald County Telephone Company)
  - 2026-06: Decoding of relay agent info sub-options in the lease user context.
- Sebastien De Groof
  - 2026-07: Add support for allocation statistics.
- Wojciech Lipiński
  - 2026-09: Fixed updating DHCP options with numeric values and no option definitions
  - 2026-09: Fixed a bug in DHCP record options handling with variable number of fields
  - 2026-09: Fixed a bug interrupting lease pulling on any unprocessable lease
  - 2026-11: Prevent unnecessary reviews of Kea configs on every pull
