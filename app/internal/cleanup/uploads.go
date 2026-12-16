// Package cleanup removes uploaded files nobody uses anymore.
package cleanup

import (
	"context"
	"log"
	"time"
)

// batchSize bounds the work of one run; leftovers are handled by the next run.
const batchSize = 500

type UploadRepo interface {
	ListOrphans(ctx context.Context, before time.Time, limit int) ([]string, error)
	DeleteIfOrphan(ctx context.Context, id string, before time.Time, remove func(key string) error) (bool, error)
	ExistingKeys(ctx context.Context, keys []string) (map[string]bool, error)
	TryCleanupLock(ctx context.Context) (release func(), ok bool, err error)
}

type ObjectStore interface {
	Delete(ctx context.Context, key string) error
	ListOlderThan(ctx context.Context, before time.Time) ([]string, error)
}

// Uploads deletes, after a grace period (TTL):
//   - orphans: uploads that no form or published version references, e.g. an image
//     replaced in the editor;
//   - strays: objects in storage without an upload row, e.g. left by a deleted
//     user (rows cascade, objects do not) or an interrupted upload.
//
// The grace period protects files being uploaded or edited right now.
type Uploads struct {
	Repo  UploadRepo
	Store ObjectStore
	TTL   time.Duration
	Now   func() time.Time // for tests; time.Now when nil
}

type Result struct {
	Orphans int
	Strays  int
	Skipped bool // another instance holds the lock
}

// RunOnce performs one cleanup pass. Errors on single files are logged and the
// file is retried next time; only setup errors are returned.
func (u *Uploads) RunOnce(ctx context.Context) (Result, error) {
	var res Result
	release, ok, err := u.Repo.TryCleanupLock(ctx)
	if err != nil {
		return res, err
	}
	if !ok {
		res.Skipped = true
		return res, nil
	}
	defer release()

	now := time.Now
	if u.Now != nil {
		now = u.Now
	}
	before := now().Add(-u.TTL)

	ids, err := u.Repo.ListOrphans(ctx, before, batchSize)
	if err != nil {
		return res, err
	}
	for _, id := range ids {
		deleted, err := u.Repo.DeleteIfOrphan(ctx, id, before, func(key string) error {
			return u.Store.Delete(ctx, key)
		})
		if err != nil {
			log.Printf("cleanup: upload %s: %v", id, err)
			continue
		}
		if deleted {
			res.Orphans++
		}
	}

	keys, err := u.Store.ListOlderThan(ctx, before)
	if err != nil {
		return res, err
	}
	for start := 0; start < len(keys); start += batchSize {
		batch := keys[start:min(start+batchSize, len(keys))]
		known, err := u.Repo.ExistingKeys(ctx, batch)
		if err != nil {
			return res, err
		}
		for _, key := range batch {
			if known[key] {
				continue
			}
			if err := u.Store.Delete(ctx, key); err != nil {
				log.Printf("cleanup: object %s: %v", key, err)
				continue
			}
			res.Strays++
		}
	}
	return res, nil
}

// Start runs RunOnce now and then every interval until ctx is cancelled.
func (u *Uploads) Start(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			res, err := u.RunOnce(ctx)
			switch {
			case err != nil:
				log.Printf("cleanup: %v", err)
			case res.Orphans > 0 || res.Strays > 0:
				log.Printf("cleanup: removed %d orphan uploads and %d stray objects", res.Orphans, res.Strays)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}
