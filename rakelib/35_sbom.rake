# SBOM generation
# Generates SPDX JSON Software Bills of Materials for local builds and packages.

##############
### Common ###
##############

# Establish Stork version
stork_version = '0.0.0'
version_file = 'backend/version.go'
text = File.open(version_file).read
text.each_line do |line|
    if line.start_with? 'const Version'
        parts = line.split('"')
        stork_version = parts[1]
    end
end
STORK_VERSION = stork_version

version_with_timestamp = "#{STORK_VERSION}.#{TIMESTAMP}"

sbom_dir = "dist/sbom"
directory sbom_dir

sbom_server_catalog_dir = File.join(sbom_dir, "catalog", "server")
directory sbom_server_catalog_dir => [SERVER_BINARY_FILE, TOOL_BINARY_FILE,
    "webui/package.json", "webui/package-lock.json"] do

    FileUtils.rm_rf(sbom_server_catalog_dir)
    FileUtils.mkdir_p(sbom_server_catalog_dir)
    [SERVER_BINARY_FILE, TOOL_BINARY_FILE, "webui/package.json", "webui/package-lock.json"].each do |path|
        FileUtils.cp(path, sbom_server_catalog_dir)
    end
end

#################
### Functions ###
#################

# Runs Syft and writes an SPDX JSON document.
# source - Syft source specifier (e.g. "file:path" or "dir:path")
# output - destination SPDX JSON path
# name - document / source name recorded in the SBOM
# version - document / source version recorded in the SBOM
def generate_spdx_sbom(source, output, name:, version:)
    out_dir = File.dirname(output)
    FileUtils.mkdir_p(out_dir)
    sh SYFT, "scan", source,
        "--enrich", "all",
        "--source-name", name,
        "--source-version", version,
        # Recorded as the supplier of every component in generated SBOMs. The EO
        # (NTIA minimum elements) conformance spec treats a missing or NOASSERTION
        # supplier as non-conformant; Syft defaults to NOASSERTION for Go modules and
        # npm packages since it cannot independently attribute them, so we declare
        # ISC - the distributor/repackager of this dependency bundle - instead. Kept
        # in sync with the vendor string in etc/dist/{agent,server}.yaml.
        "--source-supplier", "Internet Systems Consortium, Inc.",
        "-o", "spdx-json=#{output}"

    # Syft never assigns a package URL to the synthetic package that represents
    # the scanned file/directory itself (only to the dependencies it discovers
    # inside it), since there is no registry it could point to. That leaves it
    # without any PackageExternalReferences, which the EO conformance spec
    # flags. Add a generic purl identifying the artifact being built instead.
    require 'json'
    doc = JSON.parse(File.read(output))

    describes = doc["relationships"]&.find do |r|
        r["spdxElementId"] == "SPDXRef-DOCUMENT" && r["relationshipType"] == "DESCRIBES"
    end
    return if describes.nil?

    root = doc["packages"]&.find { |p| p["SPDXID"] == describes["relatedSpdxElement"] }
    return if root.nil? || !root["externalRefs"].nil?

    root["externalRefs"] = [{
        "referenceCategory" => "PACKAGE-MANAGER",
        "referenceType" => "purl",
        "referenceLocator" => "pkg:generic/#{name}@#{version}"
    }]

    File.write(output, JSON.generate(doc))
end

#############
### Files ###
#############

# The SBOM generation is optional. If Syft is not installed, it is silently
# skipped and the placeholders are generated.
AGENT_SBOM_FILE = File.join(sbom_dir, "stork-agent.spdx.json")
SERVER_SBOM_FILE = File.join(sbom_dir, "stork-server.spdx.json")

if Rake::Task[SYFT].needed?
    file AGENT_SBOM_FILE => [sbom_dir] do
        File.write AGENT_SBOM_FILE, '{ "comment": "SBOM is not generated in this build" }'
    end
    file SERVER_SBOM_FILE => [sbom_dir] do
        File.write SERVER_SBOM_FILE, '{ "comment": "SBOM is not generated in this build" }'
    end
else
    file AGENT_SBOM_FILE => [SYFT, sbom_dir, AGENT_BINARY_FILE] do
        generate_spdx_sbom(
            "file:#{AGENT_BINARY_FILE}",
            AGENT_SBOM_FILE,
            name: "isc-stork-agent",
            version: version_with_timestamp
        )
    end

    file SERVER_SBOM_FILE => [SYFT, sbom_dir, sbom_server_catalog_dir] do
        generate_spdx_sbom(
            "dir:#{sbom_server_catalog_dir}",
            SERVER_SBOM_FILE,
            name: "isc-stork-server",
            version: version_with_timestamp
        )
    end
end

#############
### Tasks ###
#############

namespace :sbom do
    desc "Generate SPDX JSON SBOM for the stork-agent binary
        Output: dist/sbom/stork-agent.spdx.json"
    task :agent => [AGENT_SBOM_FILE]

    desc "Generate SPDX JSON SBOM for stork-server + stork-tool + webui lockfile
        Inventories Go modules from the binaries and npm packages from
        webui/package-lock.json (application dependency graph, not the
        minified bundles under webui/dist).
        Output: dist/sbom/stork-server.spdx.json"
    task :server => [SERVER_SBOM_FILE]
end

desc "Generate SPDX JSON SBOMs for agent and server local builds."
task :sbom => ["sbom:agent", "sbom:server"]

namespace :clean do
    desc "Remove generated SBOM files"
    task :sbom do
        if File.exist?(sbom_dir)
            sh "rm", "-rf", sbom_dir
        end
        sidecars = FileList["dist/pkgs/*.spdx.json"]
        if !sidecars.empty?
            sh "rm", "-f", *sidecars
        end
    end
end

namespace :prepare do
    desc "Prepare SBOM-related toolkits"
    task :sbom do
        find_and_prepare_deps(__FILE__)
    end
end

namespace :check do
    desc "Check the external dependencies related to SBOM generation"
    task :sbom do
        check_deps(__FILE__)
    end
end
