package dbmigs

import (
	"github.com/go-pg/migrations/v8"
)

func init() {
	migrations.MustRegisterTx(func(db migrations.DB) error {
		_, err := db.Exec(
			`-- Lease table: add column to track when a lease was last seen in a response from the agent, and when it was deleted.
			ALTER TABLE public.lease ADD COLUMN last_seen_at integer;
			ALTER TABLE public.lease ADD COLUMN deleted_at TIMESTAMP WITHOUT TIME ZONE;
			-- Lease Update table: ditto
			ALTER TABLE public.lease_update ADD COLUMN last_seen_at integer;
			ALTER TABLE public.lease_update ADD COLUMN deleted_at TIMESTAMP WITHOUT TIME ZONE;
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
			`)
		return err
	})
}
