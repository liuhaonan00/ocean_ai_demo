package console

import (
	"context"
	"sync"
)

type batchKey struct {
	tenant, admin int64
	key           string
}

type batch struct {
	course int64
	done   chan struct{}
	result *issueResult
	err    error
}

// Completed responses live for the lifetime of this single demo process.
// Only the leader writes result and err. Closing done publishes both to waiters.
type batchCache struct {
	mu      sync.Mutex
	entries map[batchKey]*batch
}

func (b *batchCache) run(ctx context.Context, key batchKey, courseID int64, fn func() (*issueResult, error)) (*issueResult, error) {
	b.mu.Lock()
	if entry, ok := b.entries[key]; ok {
		b.mu.Unlock()
		if entry.course != courseID {
			return nil, conflict
		}
		select {
		case <-entry.done:
			return entry.result, entry.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	entry := &batch{course: courseID, done: make(chan struct{}), err: internal}
	b.entries[key] = entry
	b.mu.Unlock()

	// A rollback (including panic) must release the key and wake every waiter.
	defer func() {
		b.mu.Lock()
		if entry.err != nil {
			delete(b.entries, key)
		}
		close(entry.done)
		b.mu.Unlock()
	}()
	entry.result, entry.err = fn()
	return entry.result, entry.err
}
