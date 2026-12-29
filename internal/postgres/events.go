package postgres

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// Feed shares one LISTEN session across all HTTP streams in this process.
type Feed struct {
	mu      sync.Mutex
	clients map[chan struct{}]int64
}

func Listen(ctx context.Context, url string) *Feed {
	f := new(Feed)
	go func() {
		for ctx.Err() == nil {
			f.run(ctx, url)
			if ctx.Err() != nil {
				return
			}
			slog.Warn("task listener disconnected, retrying")
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}()
	return f
}

func (f *Feed) run(ctx context.Context, url string) {
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		return
	}
	defer conn.Close(context.Background())
	if _, err = conn.Exec(ctx, "LISTEN task_changes"); err != nil {
		return
	}
	f.mu.Lock()
	f.clients = make(map[chan struct{}]int64)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		for ch := range f.clients {
			close(ch)
		}
		f.clients = nil
	}()
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return
		}
		project, err := strconv.ParseInt(n.Payload, 10, 64)
		if err != nil {
			continue
		}
		f.mu.Lock()
		for ch, id := range f.clients {
			if id == project {
				// A single pending invalidation covers all changes since the last snapshot.
				select {
				case ch <- struct{}{}:
				default:
				}
			}
		}
		f.mu.Unlock()
	}
}

func (f *Feed) Subscribe(project int64) (<-chan struct{}, func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.clients == nil {
		return nil, nil
	}
	ch := make(chan struct{}, 1)
	f.clients[ch] = project
	return ch, func() { f.mu.Lock(); delete(f.clients, ch); f.mu.Unlock() }
}
