#!/bin/sh
set -eu

# Generates the final swagger.yaml file from swagger.in.yaml by resolving the
# includes (non-recursively).
#
# Usage: ./merge.sh
#
# The include has the following format:
#
#     $include: <path_to_file>
#
# The path to the file is relative to the directory containing this script.
# The include directive can be specified as a hash key.
#
# It doesn't parse the YAML file because it is possible to have multiple
# includes one-by-one in the same hash which is incompatible with YAML syntax.
# The script just looks for the include directive and replaces it with the
# content of the included file. It supports in-line comments.

# Run in the directory containing this script.
cd "$(dirname "$0")"

perl -ne '
    use strict;
    use warnings;

    # Match the regex pattern.
    unless (/^[ \t]*\$include:[ \t]*(.*?)[ \t]*(?:#.*)?\r?$/) {
        print;
        next;
    }

    # Check if the include path is not empty.
    my $path = $1;
    die "Error: empty include path at line $.\n" if $path eq "";

    # Retrieve content of the included file.
    open(my $fh, "<", $path)
        or die "Error: cannot read included file $path (line $.): $!\n";
    print while <$fh>;
    close($fh);
' swagger.in.yaml > swagger.yaml
