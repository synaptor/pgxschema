package pgxschema

import (
	"context"
	"fmt"
	"hash/fnv"

	"github.com/golang/glog"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Sync synchronizes the database schema to match the target schema.
//
// Sync is safe to call from multiple processes at the same time.
func Sync(ctx context.Context, pool *pgxpool.Pool, target *DatabaseSchema) error {
	current, err := Read(ctx, pool)
	if err != nil {
		return err
	}
	automated, manual, err := Plan(current, target)
	if err != nil {
		return err
	}
	if len(automated) > 0 {
		// The lock ID depends only on the database location, not on credentials or options,
		// so all instances of the same database share one lock.
		cfg := pool.Config().ConnConfig
		h := fnv.New64a()
		fmt.Fprintf(h, "pgxschema:host=%q port='%d' dbname=%q", cfg.Host, cfg.Port, cfg.Database)
		lockID := int64(h.Sum64())

		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)

		// The lock is released when the transaction ends.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", lockID); err != nil {
			return fmt.Errorf("acquiring advisory lock: %w", err)
		}

		// Another instance may have changed the schema while we waited for the lock.
		current, err = Read(ctx, tx)
		if err != nil {
			return err
		}
		automated, manual, err = Plan(current, target)
		if err != nil {
			return err
		}
		for _, stmt := range automated {
			glog.Infof("SQL migration: %s", stmt)
			if _, err := tx.Exec(ctx, stmt); err != nil {
				return err
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	for _, stmt := range manual {
		glog.Warningf("Manual migration pending: %s;", stmt)
	}
	return nil
}
