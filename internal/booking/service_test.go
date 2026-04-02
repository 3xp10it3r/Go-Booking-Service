package booking

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/3xp10it3r/Go-Seat-Booking-Service/internal/adapters/redis"
	"github.com/google/uuid"
)

func TestConcurrentBooking_ExactlyOneWins(t *testing.T) {
	// store := NewMemoryStore()
	// store := NewConcurrentStore()
	store := NewRedisStore(redis.NewClient("localhost:6379"))
	svc := NewService(store)

	const numGoRoutines = 100_000 // 100k users trying to book a seat at the same time

	var (
		successes atomic.Int64
		failures  atomic.Int64
		wg        sync.WaitGroup
	)

	wg.Add(numGoRoutines)

	for i := range numGoRoutines {
		go func(userNum int) {
			defer wg.Done()
			err := svc.Book(Booking{
				MovieID: "screen-1",
				SeatID:  "A7",
				UserID:  uuid.New().String(),
			})

			if err == nil {
				successes.Add(1)
			} else {
				failures.Add(1)
			}
		}(i)
	}

	wg.Wait()

	if got := successes.Load(); got != 1 {
		t.Errorf("Expected exactly 1 success, got %d", got)
	}

	if got := failures.Load(); got != int64(numGoRoutines-1) {
		t.Errorf("expected %d failures, got %d", numGoRoutines-1, got)
	}
}
