package dbmigs

import (
	"github.com/go-pg/migrations/v8"
)

func init() {
	migrations.MustRegisterTx(func(db migrations.DB) error {
		_, err := db.Exec(`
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
`)
		return err
	}, func(db migrations.DB) error {
		_, err := db.Exec(
			`drop function inet4_to_bigint;
			drop function bigint_to_inet4;
			drop function clamp_cidr;`)
		return err
	})
}
