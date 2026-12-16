package cleanup

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type fakeRepo struct {
	rows     map[string]string // upload id -> object key
	orphans  []string
	locked   bool
	released bool
}

func (r *fakeRepo) ListOrphans(context.Context, time.Time, int) ([]string, error) {
	return r.orphans, nil
}

func (r *fakeRepo) DeleteIfOrphan(_ context.Context, id string, _ time.Time, remove func(string) error) (bool, error) {
	key, ok := r.rows[id]
	if !ok {
		return false, nil
	}
	if err := remove(key); err != nil {
		return false, err // row kept, like a rolled back transaction
	}
	delete(r.rows, id)
	return true, nil
}

func (r *fakeRepo) ExistingKeys(_ context.Context, keys []string) (map[string]bool, error) {
	out := map[string]bool{}
	for _, k := range r.rows {
		if slices.Contains(keys, k) {
			out[k] = true
		}
	}
	return out, nil
}

func (r *fakeRepo) TryCleanupLock(context.Context) (func(), bool, error) {
	if r.locked {
		return nil, false, nil
	}
	return func() { r.released = true }, true, nil
}

type fakeStore struct {
	objects map[string]bool
	failOn  string
}

func (s *fakeStore) Delete(_ context.Context, key string) error {
	if key == s.failOn {
		return errors.New("storage down")
	}
	delete(s.objects, key)
	return nil
}

func (s *fakeStore) ListOlderThan(context.Context, time.Time) ([]string, error) {
	var keys []string
	for k := range s.objects {
		keys = append(keys, k)
	}
	return keys, nil
}

func TestRunOnce(t *testing.T) {
	repo := &fakeRepo{
		rows:    map[string]string{"used": "u/used.png", "old": "u/old.png", "fails": "u/fails.png"},
		orphans: []string{"old", "fails"},
	}
	store := &fakeStore{
		objects: map[string]bool{"u/used.png": true, "u/old.png": true, "u/fails.png": true, "gone-user/x.png": true},
		failOn:  "u/fails.png",
	}
	res, err := (&Uploads{Repo: repo, Store: store, TTL: time.Hour}).RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Orphans != 1 || res.Strays != 1 {
		t.Fatalf("result = %+v", res)
	}
	// Referenced file and the one whose delete failed (retried next run) stay.
	if !store.objects["u/used.png"] || !store.objects["u/fails.png"] || repo.rows["fails"] == "" {
		t.Fatalf("kept wrong files: objects=%v rows=%v", store.objects, repo.rows)
	}
	if store.objects["u/old.png"] || store.objects["gone-user/x.png"] {
		t.Fatalf("orphan or stray not removed: %v", store.objects)
	}
	if !repo.released {
		t.Fatal("lock not released")
	}
}

func TestRunOnceSkipsWhenLocked(t *testing.T) {
	repo := &fakeRepo{locked: true, rows: map[string]string{}}
	store := &fakeStore{objects: map[string]bool{"x": true}}
	res, err := (&Uploads{Repo: repo, Store: store, TTL: time.Hour}).RunOnce(context.Background())
	if err != nil || !res.Skipped || !store.objects["x"] {
		t.Fatalf("res=%+v err=%v objects=%v", res, err, store.objects)
	}
}
