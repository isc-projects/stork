#!/usr/bin/env perl

# Generates the final swagger.yaml file from swagger.in.yaml by resolving the
# includes (non-recursively).
#
# Usage: ./merge.pl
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

use strict;
use warnings;
use File::Basename;

my $input_path = "swagger.in.yaml";
my $output_path = "swagger.yaml";

# Run in the directory containing this script.
my $script_dir = dirname($0);
chdir($script_dir) or die "Error: cannot change directory to $script_dir: $!\n";

# Open the input and output files.
open(my $in, "<", $input_path)
    or die "Error: cannot read input file $input_path: $!\n";
open(my $out, ">", $output_path)
    or die "Error: cannot write output file $output_path: $!\n";

while (my $line = <$in>) {
    # Match the regex pattern.
    unless ($line =~ /^[ \t]*\$include:[ \t]*(.*?)[ \t]*(?:#.*)?\r?$/) {
        # It isn't include. Copy the line to the output file.
        print $out $line;
        next;
    }

    # Check if the include path is not empty.
    my $path = $1;
    die "Error: empty include path at line $.\n" if $path eq "";

    # Retrieve content of the included file.
    open(my $fh, "<", $path)
        or die "Error: cannot read included file $path (line $.): $!\n";
    # Copy all lines from the included file into the output file.
    print $out $_ while <$fh>;
    # Close the include file.
    close($fh);
}

# Close the files.
close($in);
close($out) or die "Error: cannot write output file $output_path: $!\n";
