package activity

import (
	"context"
	"sync"
	"time"
)

// keep is how many events the feed remembers.
const keep = 5000

// Feed is an append-only list of events. It's safe for concurrent use.
type Feed struct {
	mu      sync.Mutex
	events  []Event
	seq     uint64
	waiters []chan struct{}
}

// NewFeed returns an empty feed.
func NewFeed() *Feed { return &Feed{} }

// Add appends events, numbering them, and wakes waiters.
func (f *Feed) Add(evs ...Event) {
	if len(evs) == 0 {
		return
	}
	f.mu.Lock()
	for _, e := range evs {
		f.seq++
		e.Seq = f.seq
		if e.Time.IsZero() {
			e.Time = time.Now().UTC().Truncate(time.Second)
		}
		f.events = append(f.events, e)
	}
	if len(f.events) > keep {
		f.events = append([]Event(nil), f.events[len(f.events)-keep:]...)
	}
	ws := f.waiters
	f.waiters = nil
	f.mu.Unlock()
	for _, w := range ws {
		close(w)
	}
}

// Seq is the number of the last event.
func (f *Feed) Seq() uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.seq
}

// Since returns up to limit events after seq that keep accepts.
func (f *Feed) Since(seq uint64, keep func(Event) bool, limit int) []Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Event
	for _, e := range f.events {
		if e.Seq > seq && (keep == nil || keep(e)) {
			out = append(out, e)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}

// Wait returns the events after seq that keep accepts, waiting up to
// timeout for at least one.
func (f *Feed) Wait(ctx context.Context, seq uint64, keep func(Event) bool, limit int, timeout time.Duration) []Event {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		if evs := f.Since(seq, keep, limit); len(evs) > 0 {
			return evs
		}
		f.mu.Lock()
		w := make(chan struct{})
		f.waiters = append(f.waiters, w)
		f.mu.Unlock()
		select {
		case <-w:
		case <-deadline.C:
			return nil
		case <-ctx.Done():
			return nil
		}
	}
}
