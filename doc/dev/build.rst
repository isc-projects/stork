************
Build System
************

The build system for Stork is based on Rake. Rake is a build automation tool
similar to Make. It is used to automate the build process for Stork.

``rake build:server`` will build the Stork server.
``rake build:agent`` will build the Stork agent.
``rake build:tool`` will build the Stork tools.


SBOM Generation
===============

Starting with Stork 2.7.0, Stork is able to optionally generate Software Bill of Material
(SBOM). To enable this capability, you need Syft tool installed on your system.
The generation of SBOM is optional. If the tool is not present, SBOM files will
not be generated.

You can generate them explicitly ``rake sbom`` or for specific components
(``rake sbom:server``, ``rake sbom:agent``). If Syft is present, the SBOM files
will be generated and included in packages.

You can verify if the SBOM files meet the requirements. There are various tools,
but one we've been using in the past is `sbom-conformance`. This is a separate,
optional tool that can be installed independently. See
https://github.com/google/sbom-conformance for details.

Once the SBOM files are generated, you can verify them:

.. code-block:: shell

    # Verify the SBOM files against the NTIA specification
    sbom-conformance -specs eo -sbom dist/sbom/stork-agent.spdx.json

    # Verify the SBOM files against the SPDX specification
    sbom-conformance -specs spdx -sbom dist/sbom/stork-agent.spdx.json
