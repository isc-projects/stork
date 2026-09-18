#!/bin/bash
set -euo pipefail

# Resolves the includes in the YAML file recursively and generates the final,
# compiled YAML file.
# Usage: resolve_includes <source_file> > <output_file>
#
# The include has the following format:
#
#     $include: <path_to_file>
#
# The path to the file is relative to the including file.
# The include directive can be specified as a hash key.
#
# It doesn't parse the YAML file because it is possible to have multiple
# includes one-by-one in the same hash which is incompatible with YAML syntax.
# The function just looks for the include directive and replaces it with the
# content of the included file. It supports in-line comments.
resolve_includes() {
    local source_file="$1"
    local base_dir line include_path include_file

    base_dir="$(dirname "$source_file")"
    while IFS= read -r line || [ -n "$line" ]; do
        if [[ "$line" =~ ^[[:space:]]*\$include:[[:space:]]*([^[:space:]]+)[[:space:]]*$ ]]; then
            include_path="${BASH_REMATCH[1]}"
            if [[ "$include_path" = /* ]]; then
                include_file="$include_path"
            else
                include_file="$base_dir/$include_path"
            fi
            resolve_includes "$include_file"
        else
            printf '%s\n' "$line"
        fi
    done < "$source_file"
}

# Run in the directory containing this script.
cd "$(dirname "${BASH_SOURCE[0]}")"
# Generate the final swagger.yaml file from swagger.in.yaml.
resolve_includes "swagger.in.yaml" > "swagger.yaml"
