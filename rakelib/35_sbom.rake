# SBOM generation
# Generates SPDX JSON Software Bills of Materials for local builds and packages.
# Requires Syft on PATH. If Syft is not detected, generation is skipped.

require 'json'

# Recorded as the supplier of every component in generated SBOMs. The EO
# (NTIA minimum elements) conformance spec treats a missing or NOASSERTION
# supplier as non-conformant; Syft defaults to NOASSERTION for Go modules and
# npm packages since it cannot independently attribute them, so we declare
# ISC - the distributor/repackager of this dependency bundle - instead. Kept
# in sync with the vendor string in etc/dist/{agent,server}.yaml.
SBOM_SUPPLIER = "Internet Systems Consortium, Inc."

SBOM_DIR = "dist/sbom"
directory SBOM_DIR

AGENT_SBOM_LOCAL_FILE = File.join(SBOM_DIR, "stork-agent.spdx.json")
SERVER_SBOM_LOCAL_FILE = File.join(SBOM_DIR, "stork-server.spdx.json")

SERVER_SBOM_CATALOG_DIR = File.join(SBOM_DIR, "catalog", "server")

CLEAN.append SBOM_DIR

# Returns true when Syft is available; otherwise prints a skip note and returns false.
def require_syft_or_skip
    if SYFT.nil?
        puts "NOTE: Syft was not found, so SBOM generation is skipped."
        return false
    end
    true
end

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
        "--source-supplier", SBOM_SUPPLIER,
        "-o", "spdx-json=#{output}"
    add_root_package_external_ref(output, name, version)
end

# Syft never assigns a package URL to the synthetic package that represents
# the scanned file/directory itself (only to the dependencies it discovers
# inside it), since there is no registry it could point to. That leaves it
# without any PackageExternalReferences, which the EO conformance spec
# flags. Add a generic purl identifying the artifact being built instead.
def add_root_package_external_ref(output, name, version)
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

# Stages Go binaries and the webui lockfile for a single Syft scan covering
# both backend and UI application dependencies.
def stage_server_sbom_catalog(server_binary, tool_binary)
    FileUtils.rm_rf(SERVER_SBOM_CATALOG_DIR)
    FileUtils.mkdir_p(SERVER_SBOM_CATALOG_DIR)
    FileUtils.cp(server_binary, File.join(SERVER_SBOM_CATALOG_DIR, "stork-server"))
    FileUtils.cp(tool_binary, File.join(SERVER_SBOM_CATALOG_DIR, "stork-tool"))
    FileUtils.cp("webui/package.json", File.join(SERVER_SBOM_CATALOG_DIR, "package.json"))
    FileUtils.cp("webui/package-lock.json", File.join(SERVER_SBOM_CATALOG_DIR, "package-lock.json"))
    SERVER_SBOM_CATALOG_DIR
end

# Path of the SBOM embedded in a staged package tree.
def package_embedded_sbom_path(component)
    File.join("dist", component, "usr", "share", "doc", "isc-stork-#{component}", "sbom.spdx.json")
end

# Writes an SPDX SBOM into the staged package tree for embedding via nfpm.
def generate_embedded_package_sbom(component, source, name:, version:)
    output = package_embedded_sbom_path(component)
    generate_spdx_sbom(source, output, name: name, version: version)
    output
end

# Copies the SBOM next to each matching package file in dist/pkgs/.
def write_package_sbom_sidecars(component, sbom_path)
    packages = FileList[File.join("dist/pkgs", "isc-stork-#{component}*.{deb,rpm,apk}")]
        .exclude("**/*.spdx.json")
        .exclude("**/*-built.pkg")
    if packages.empty?
        fail "No isc-stork-#{component} package found in dist/pkgs to attach SBOM sidecar"
    end
    packages.each do |pkg|
        sidecar = "#{pkg}.spdx.json"
        FileUtils.cp(sbom_path, sidecar)
        puts "Wrote SBOM sidecar: #{sidecar}"
    end
end

# Writes the embedded SPDX SBOM into the staged package tree before nfpm runs.
# When Syft is missing, removes any stale embedded SBOM from a previous build.
def prepare_package_sbom(component)
    unless require_syft_or_skip
        FileUtils.rm_f(package_embedded_sbom_path(component))
        return
    end

    version = "#{STORK_VERSION}.#{TIMESTAMP}"
    case component
    when "agent"
        source = "file:#{AGENT_BINARY_FILE}"
        name = "isc-stork-agent"
    when "server"
        catalog = stage_server_sbom_catalog(SERVER_BINARY_FILE, TOOL_BINARY_FILE)
        source = "dir:#{catalog}"
        name = "isc-stork-server"
    else
        fail "Unknown SBOM package component: #{component}"
    end

    generate_embedded_package_sbom(component, source, name: name, version: version)
end

# File tasks for the SBOMs embedded in the staged package trees. Modeling
# these as Rake file tasks (rather than only calling prepare_package_sbom
# from inside the package stub's action) lets Rake notice when the embedded
# SBOM is missing - e.g. a stale package stub left over from before this file
# existed - and rebuild the package instead of silently skipping it.
AGENT_EMBEDDED_SBOM_FILE = package_embedded_sbom_path("agent")
file AGENT_EMBEDDED_SBOM_FILE => [AGENT_BINARY_FILE] do
    prepare_package_sbom("agent")
end

SERVER_EMBEDDED_SBOM_FILE = package_embedded_sbom_path("server")
file SERVER_EMBEDDED_SBOM_FILE => [
    SERVER_BINARY_FILE, TOOL_BINARY_FILE, "webui/package.json", "webui/package-lock.json"
] do
    prepare_package_sbom("server")
end

# Returns the nfpm config to use for packaging. nfpm does not expand env vars in
# contents.src, so when the embedded SBOM is absent the SBOM content entries are
# stripped into a temporary config under dist/pkgs/.
def nfpm_config_for_package(base_config, component)
    if File.exist?(package_embedded_sbom_path(component))
        return base_config
    end

    out = File.join("dist/pkgs", "#{component}-nfpm-without-sbom.yaml")
    FileUtils.mkdir_p(File.dirname(out))
    filtered = File.readlines(base_config).reject { |line| line.include?("sbom.spdx.json") }
    File.write(out, filtered.join)
    out
end

# Attaches SPDX sidecars next to produced package files in dist/pkgs/.
# No-op when SBOM generation was skipped.
def attach_package_sbom_sidecars(component)
    sbom_path = package_embedded_sbom_path(component)
    if !File.exist?(sbom_path)
        return
    end
    write_package_sbom_sidecars(component, sbom_path)
end

file AGENT_SBOM_LOCAL_FILE => [SBOM_DIR, AGENT_BINARY_FILE] do
    generate_spdx_sbom(
        "file:#{AGENT_BINARY_FILE}",
        AGENT_SBOM_LOCAL_FILE,
        name: "stork-agent",
        version: STORK_VERSION
    )
end

file SERVER_SBOM_LOCAL_FILE => [
    SBOM_DIR, SERVER_BINARY_FILE, TOOL_BINARY_FILE,
    "webui/package.json", "webui/package-lock.json"
] do
    catalog = stage_server_sbom_catalog(SERVER_BINARY_FILE, TOOL_BINARY_FILE)
    generate_spdx_sbom(
        "dir:#{catalog}",
        SERVER_SBOM_LOCAL_FILE,
        name: "stork-server",
        version: STORK_VERSION
    )
end

namespace :sbom do
    desc "Generate SPDX JSON SBOM for the stork-agent binary
        Requires Syft on PATH; skipped with a note when Syft is missing.
        Output: dist/sbom/stork-agent.spdx.json"
    task :agent do
        next unless require_syft_or_skip
        Rake::Task[AGENT_SBOM_LOCAL_FILE].invoke
    end

    desc "Generate SPDX JSON SBOM for stork-server + stork-tool + webui lockfile
        Inventories Go modules from the binaries and npm packages from
        webui/package-lock.json (application dependency graph, not the
        minified bundles under webui/dist).
        Requires Syft on PATH; skipped with a note when Syft is missing.
        Output: dist/sbom/stork-server.spdx.json"
    task :server do
        next unless require_syft_or_skip
        Rake::Task[SERVER_SBOM_LOCAL_FILE].invoke
    end
end

desc "Generate SPDX JSON SBOMs for agent and server local builds
    Requires Syft on PATH; skipped with a note when Syft is missing."
task :sbom do
    next unless require_syft_or_skip
    Rake::Task["sbom:agent"].invoke
    Rake::Task["sbom:server"].invoke
end

namespace :clean do
    desc "Remove generated SBOM files"
    task :sbom do
        if File.exist?(SBOM_DIR)
            sh "rm", "-rf", SBOM_DIR
        end
        sidecars = FileList["dist/pkgs/*.spdx.json"]
        if !sidecars.empty?
            sh "rm", "-f", *sidecars
        end
    end
end

namespace :prepare do
    desc "Prepare SBOM generation (Syft must be installed on the system; nothing is downloaded)"
    task :sbom do
        if SYFT.nil?
            puts "Detected Syft version: not found, SBOM generation skipped"
        else
            puts "Syft is available at #{SYFT}"
        end
    end
end

namespace :check do
    desc "Check the external dependencies related to SBOM generation"
    task :sbom do
        if SYFT.nil?
            puts "[MISS] syft (optional; SBOM generation will be skipped)"
        else
            puts "[ OK ] syft (#{SYFT})"
        end
    end
end
