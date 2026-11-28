package storage

import (
	"context"
	"sync"
	"testing"

	"pingo/internal/models"
)

func TestMemoryKeepsOrderAndDistinctIDs(t *testing.T) {
	store := NewMemory()
	if got := mustListSubs(t, store); got == nil || len(got) != 0 {
		t.Fatalf("List should return an empty array, got %#v", got)
	}
	a := mustCreateSub(t, store, models.Subscription{SubName: "First"})
	b := mustCreateSub(t, store, models.Subscription{SubName: "Second"})
	if a.ID != "sub_1" || b.ID != "sub_2" {
		t.Fatalf("unexpected ids: %s and %s", a.ID, b.ID)
	}
	got := mustListSubs(t, store)
	if len(got) != 2 || got[0].SubName != "First" || got[1].SubName != "Second" {
		t.Errorf("wrong creation order: %+v", got)
	}
}

func TestMemoryConcurrentCreate(t *testing.T) {
	store := NewMemory()
	const count = 30
	var wg sync.WaitGroup
	wg.Add(count)
	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()
			mustCreateSub(t, store, models.Subscription{SubName: "Concurrent"})
		}()
	}
	wg.Wait()
	if len(mustListSubs(t, store)) != count {
		t.Errorf("want %d subscriptions; got %d", count, len(mustListSubs(t, store)))
	}
}

func mustListSubs(t *testing.T, store *Memory) []models.Subscription {
	t.Helper()
	subs, err := store.ListSubs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return subs
}

func mustCreateSub(t *testing.T, store *Memory, sub models.Subscription) models.Subscription {
	t.Helper()
	created, err := store.CreateSub(context.Background(), sub)
	if err != nil {
		t.Fatal(err)
	}
	return created
}
