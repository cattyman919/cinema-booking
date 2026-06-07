package booking

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/cattyman919/cinema-booking/internal/adapters/redis"
	"github.com/google/uuid"
)

func TestConccurentBookiing_ExactlyOneWins(t *testing.T) {
	store := NewRedisStore(redis.NewClient("localhost:6379"))

	// Clear all keys before testing
	// Could be better handled
	_ = store.rdb.FlushAll(context.Background())

	svc, err := NewService(store)
	if err != nil {
		t.Errorf("failed to create service")
	}

	// 100k users trying to book a seat at the same time
	const numGoroutines = 5

	var (
		successes atomic.Int64
		failures  atomic.Int64
		wg        sync.WaitGroup
	)

	for range numGoroutines {
		wg.Go(func() {

			booking := Booking{
				MovieID: "screen-1",
				SeatID:  "A1",
				UserID:  uuid.New().String()}

			if _, err := svc.Book(booking); err != nil {
				slog.Error("Failed to book", "Err", err)
				failures.Add(1)
			} else {
				successes.Add(1)
			}

		})
	}
	wg.Wait()

	if got := successes.Load(); got != 1 {
		t.Errorf("expected exactly 1 sucess, got %d", got)
	}

	if got := failures.Load(); got != int64(numGoroutines-1) {
		t.Errorf("expected %d failures, got %d", numGoroutines-1, got)
	}
}
