-- This file contains the original (un-mangled) SQL queries for the heat
-- map/histogram feature. It is preserved as an artifact so that future
-- developers can see how the queries were written/constructed prior to getting
-- mangled by GoPG.

-- Top and bottom of a subnet
select network(prefix) as lower, broadcast(prefix) as upper from subnet where id=12;

-- Top and bottom of all subnets in a particular family
select min(network(prefix)), max(broadcast(prefix)) from subnet where family(prefix) = 4;

-- Sparse histogram (only buckets with non-zero values)
with lease_ips as (select distinct ip_address from lease) select width_bucket(ip_address - '0.0.0.0'::inet, inet_to_bigint('192.110.111.0'), inet_to_bigint('192.110.111.255'), 128) as bucket, count(ip_address) as frequency from lease_ips group by 1 order by 1;

-- Convert an IPv4 address to its integer representation. For example, 1.1.1.1
-- is 16843009, and 192.168.1.1 is 3232235777. width_bucket() only accepts
-- numeric types, and inet is not a numeric type. This is a lossless, reversible
-- transformation which enables width_bucket() to operate on IPv4 addresses as
-- if they were numbers.
create function inet4_to_bigint(ip_address inet) returns bigint
	language sql
	immutable
	leakproof
	returns null on null input
	return ip_address - '0.0.0.0'::inet;

-- Convert a bigint which represents an IPv4 address into an inet. For example,
-- 16843009 is 1.1.1.1, and 3232235777 is 192.168.1.1. width_bucket() only
-- accepts numeric types, so this undoes the workaround from inet4_to_bigint in
-- order to ensure IP addresses are presented in the conventional format.
create function bigint_to_inet4(mangled_ip bigint) returns inet
	language sql
	immutable
	leakproof
	returns null on null input
	return mangled_ip + '0.0.0.0'::inet;

-- Clamp the provided address such that the netmask is at most N bits. This has
-- the effect of ensuring that the subnet is no smaller (by number of included
-- addresses) than a /N.
create function clamp_cidr(subnet cidr, n int) returns cidr
	language sql
	immutable
	leakproof
	returns null on null input
	return set_masklen(subnet, least(n, masklen(subnet)));

-- Histogram area should always cover at minimum a /24
-- Histogram buckets should always be 256
-- Histogram bucket size can be computed as 2^(24-n) where n is the size of the netmask for the histogram area
-- 
-- Query that does everything for one subnet.
with
	-- This is the list of unique IP addresses known for a subnet. Distinct is
	-- required to ensure each lease is counted only once across all HA
	-- relationships.
	formatted_data as (	
		select distinct ip_address from lease where subnet_id = 13
	),
	-- Compute the parameters of the bucket
	bucket_settings as (
		select
			-- Always show 256 buckets.
			256 as bucket_count,
			-- Ensure that the smallest possible chart area is a /24 (with 256
			-- addresses in it).
			inet4_to_bigint(network(clamp_cidr(prefix, 24))) as min_value,
			inet4_to_bigint(broadcast(clamp_cidr(prefix, 24))) as max_value,
			-- Compute the size of the bucket (number of IPs in the bucket).
			power(2, 24 - least(masklen(prefix), 24)) as bucket_size
		from subnet where id = 13
	),
	histogram as (
		select
			-- Do the histogram bucket size computation based on the IP, the chart
			-- area, and the static bucket count.
			width_bucket(
				inet4_to_bigint(ip_address),
				bucket_settings.min_value,
				bucket_settings.max_value,
				(select bucket_count from bucket_settings)
			) as bucket,
			-- Aggregate the results by counting unique IPs per bucket.
			count(ip_address) as frequency
		from formatted_data, bucket_settings group by bucket order by bucket
	),
	-- Compute the boundaries of each histogram bucket so that consumers of this
	-- data can easily determine which range of IPs is included in each bucket.
	all_buckets as (
		select
			fill_buckets.bucket as bucket,
			floor(
				bucket_settings.min_value + (fill_buckets.bucket - 1) * (
					bucket_settings.max_value - bucket_settings.min_value + 1
				) / (select bucket_count from bucket_settings)
			)::bigint as min_value,
			floor(
				bucket_settings.min_value + fill_buckets.bucket * (
					bucket_settings.max_value - bucket_settings.min_value
				) / (select bucket_count from bucket_settings)
			)::bigint as max_value
		from bucket_settings, generate_series(1, bucket_settings.bucket_count) as fill_buckets (bucket)
	)
-- Final query which assembles all of the above into a useful result.
select
	all_buckets.bucket as bucket,
	bigint_to_inet4(all_buckets.min_value) as bucket_bottom,
	bigint_to_inet4(all_buckets.max_value) as bucket_top,
	sum(coalesce(histogram.frequency, 0)) as frequency,
	sum(coalesce(histogram.frequency, 0)) / (select bucket_size from bucket_settings) as frequency_percent
from all_buckets
-- Join the histogram data with the list of all buckets so that the data
-- includes bucket boundaries and the list includes rows with frequency 0 for
-- empty buckets.
full outer join histogram on all_buckets.bucket = histogram.bucket
-- The bucket_bottom and bucket_top look redundant, but they must appear in the
-- "group by" clause or PostgreSQL will not allow all_buckets.min_value or
-- all_buckets.max_value to appear in the "select" clause.
group by all_buckets.bucket, bucket_bottom, bucket_top
order by all_buckets.bucket;

-- Query that does everything for *every* subnet.
with
	-- This is the list of unique IP addresses known for a particular address
	-- family. Distinct is necessary to ensure leases from each member of an HA
	-- relationship are not over-counted.
	formatted_data as (	
		select distinct ip_address from lease where family(ip_address) = 4
	),
	-- Compute the parameters of the bucket
	bucket_settings as (
		select
			-- Always show 256 buckets.
			256 as bucket_count,
			-- Ensure that the smallest possible chart area is a /24 (with 256
			-- addresses in it) and that the chart area covers the smallest subnet
			-- (down to /24) that contains every other subnet known to Stork (for this
			-- address family).
			inet4_to_bigint(network(clamp_cidr(inet_merge(min(prefix), max(prefix)), 24))) as min_value,
			inet4_to_bigint(broadcast(clamp_cidr(inet_merge(min(prefix), max(prefix)), 24))) as max_value,
			-- Compute the size of each of the buckets (number of IPs in the bucket).
			power(2, 24 - least(masklen(inet_merge(min(prefix), max(prefix))), 24)) as bucket_size
		from subnet where family(prefix) = 4
	),
	histogram as (
		select
			-- Do the histogram bucket size computation based on the IP, the chart
			-- area, and the static bucket count.
			width_bucket(
				inet4_to_bigint(ip_address),
				bucket_settings.min_value,
				bucket_settings.max_value,
				(select bucket_count from bucket_settings)
			) as bucket,
			-- Aggregate the results by counting unique IPs per bucket.
			count(ip_address) as frequency
		from formatted_data, bucket_settings group by bucket order by bucket
	),
	-- Compute the boundaries of each histogram bucket so that consumers of this
	-- data can easily determine which range of IPs is included in each bucket.
	all_buckets as (
		select
			fill_buckets.bucket as bucket,
			floor(
				bucket_settings.min_value + (fill_buckets.bucket - 1) * (
					bucket_settings.max_value - bucket_settings.min_value + 1
				) / (select bucket_count from bucket_settings)
			)::bigint as min_value,
			floor(
				bucket_settings.min_value + fill_buckets.bucket * (
					bucket_settings.max_value - bucket_settings.min_value
				) / (select bucket_count from bucket_settings)
			)::bigint as max_value
		from bucket_settings, generate_series(1, bucket_settings.bucket_count) as fill_buckets (bucket)
	)
-- Final query which assembles all of the above into a useful result.
select
	all_buckets.bucket as bucket,
	bigint_to_inet4(all_buckets.min_value) as bucket_bottom,
	bigint_to_inet4(all_buckets.max_value) as bucket_top,
	sum(coalesce(histogram.frequency, 0)) as frequency,
	sum(coalesce(histogram.frequency, 0)) / (select bucket_size from bucket_settings) as frequency_percent
from all_buckets
-- Join the histogram data with the list of all buckets so that the data
-- includes bucket boundaries and the list includes rows with frequency 0 for
-- empty buckets.
full outer join histogram on all_buckets.bucket = histogram.bucket
-- The bucket_bottom and bucket_top look redundant, but they must appear in the
-- "group by" clause or PostgreSQL will not allow all_buckets.min_value or
-- all_buckets.max_value to appear in the "select" clause.
group by all_buckets.bucket, bucket_bottom, bucket_top
order by all_buckets.bucket;
