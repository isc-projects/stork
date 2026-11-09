package dbmigs

import (
	"github.com/go-pg/migrations/v8"
)

func init() {
	migrations.MustRegisterTx(func(db migrations.DB) error {
		_, err := db.Exec(
			`-- Lease table: add column to track when a lease was last seen in a response from the agent, and when it was deleted.
			ALTER TABLE public.lease ADD COLUMN last_seen_at BIGINT NOT NULL DEFAULT 0;
			ALTER TABLE public.lease ADD COLUMN deleted_at TIMESTAMP WITHOUT TIME ZONE;
			-- Lease Update table: ditto
			ALTER TABLE public.lease_update ADD COLUMN last_seen_at BIGINT NOT NULL DEFAULT 0;
			ALTER TABLE public.lease_update ADD COLUMN deleted_at TIMESTAMP WITHOUT TIME ZONE;
			-- #2810: Lease structure uses uint32, but database uses int32, preventing some valid leases from being stored.
			ALTER TABLE public.lease ALTER COLUMN valid_lifetime SET DATA TYPE BIGINT;
			ALTER TABLE public.lease_update ALTER COLUMN valid_lifetime SET DATA TYPE BIGINT;
			ALTER TABLE public.lease ALTER COLUMN iaid SET DATA TYPE BIGINT;
			ALTER TABLE public.lease_update ALTER COLUMN iaid SET DATA TYPE BIGINT;
			ALTER TABLE public.lease ALTER COLUMN preferred_lifetime SET DATA TYPE BIGINT;
			ALTER TABLE public.lease_update ALTER COLUMN preferred_lifetime SET DATA TYPE BIGINT;
			-- The Go code allows uint64 here, which will exceed what this data type can store several billion years in the future. I don't think we need to care about this. If Stork is still in use that far in the future, I will consider it an incredible accomplishment.
			ALTER TABLE public.lease ALTER COLUMN cltt SET DATA TYPE BIGINT;
			ALTER TABLE public.lease_update ALTER COLUMN cltt SET DATA TYPE BIGINT;
			ALTER TABLE public.lease ALTER COLUMN hw_type SET DATA TYPE BIGINT;
			ALTER TABLE public.lease_update ALTER COLUMN hw_type SET DATA TYPE BIGINT;
			`)
		return err
	}, func(db migrations.DB) error {
		_, err := db.Exec(
			`-- Lease table: remove columns that were not in the prior version of the schema.
			ALTER TABLE public.lease DROP COLUMN last_seen_at;
			ALTER TABLE public.lease DROP COLUMN deleted_at;
			-- Lease Update table: ditto
			ALTER TABLE public.lease_update DROP COLUMN last_seen_at;
			ALTER TABLE public.lease_update DROP COLUMN deleted_at;
			-- #2810: Change columns back to data types that are too small. Clamp values that exceed the new (old) limits to the new upper boundary. This avoids losing *all* of the data in affected rows, in favor of corrupting *some* of it.
			-- valid_lifetime
			UPDATE public.lease SET valid_lifetime = (2 ^ 31) - 1 WHERE valid_lifetime >= (2 ^ 31);
			ALTER TABLE public.lease ALTER COLUMN valid_lifetime SET DATA TYPE INTEGER;
			UPDATE public.lease_update SET valid_lifetime = (2 ^ 31) - 1 WHERE valid_lifetime >= (2 ^ 31);
			ALTER TABLE public.lease_update ALTER COLUMN valid_lifetime SET DATA TYPE INTEGER;
			-- iaid
			UPDATE public.lease SET iaid = (2 ^ 31) - 1 WHERE iaid >= (2 ^ 31);
			ALTER TABLE public.lease ALTER COLUMN iaid SET DATA TYPE INTEGER;
			UPDATE public.lease_update SET iaid = (2 ^ 31) - 1 WHERE iaid >= (2 ^ 31);
			ALTER TABLE public.lease_update ALTER COLUMN iaid SET DATA TYPE INTEGER;
			-- preferred_lifetime
			UPDATE public.lease SET preferred_lifetime = (2 ^ 31) - 1 WHERE preferred_lifetime >= (2 ^ 31);
			ALTER TABLE public.lease ALTER COLUMN preferred_lifetime SET DATA TYPE INTEGER;
			UPDATE public.lease_update SET preferred_lifetime = (2 ^ 31) - 1 WHERE preferred_lifetime >= (2 ^ 31);
			ALTER TABLE public.lease_update ALTER COLUMN preferred_lifetime SET DATA TYPE INTEGER;
			-- cltt
			UPDATE public.lease SET cltt = (2 ^ 31) - 1 WHERE cltt >= (2 ^ 31);
			ALTER TABLE public.lease ALTER COLUMN cltt SET DATA TYPE INTEGER;
			UPDATE public.lease_update SET cltt = (2 ^ 31) - 1 WHERE cltt >= (2 ^ 31);
			ALTER TABLE public.lease_update ALTER COLUMN cltt SET DATA TYPE INTEGER;
			-- hw_type
			UPDATE public.lease SET hw_type = (2 ^ 31) - 1 WHERE hw_type >= (2 ^ 31);
			ALTER TABLE public.lease ALTER COLUMN hw_type SET DATA TYPE INTEGER;
			UPDATE public.lease_update SET hw_type = (2 ^ 31) - 1 WHERE hw_type >= (2 ^ 31);
			ALTER TABLE public.lease_update ALTER COLUMN hw_type SET DATA TYPE INTEGER;
			`)
		return err
	})
}
