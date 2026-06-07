package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	redis "github.com/redis/go-redis/v9"
)

// Hold Timeout
const defaultHoldTTL = 2 * time.Minute

// seat:{movieID}:{seatID} -> session JSON (TTL = held, no TTL = confirmed)
// session:{sessionID} -> seat key (reverse lookup)
type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(rdb *redis.Client) *RedisStore {
	return &RedisStore{
		rdb: rdb,
	}
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) Book(b Booking) error {
	session, err := s.hold(b)
	if err != nil {
		return err
	}

	slog.Info("Session Booked", "Session", session)

	return nil
}

func (s *RedisStore) ListBookings(movieID string) []Booking {
	// result := make([]Booking, 0, len(s.bookings))
	//
	// return result
	return []Booking{}
}

func seatKey(b Booking) string {
	return fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)
}

func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()

	ctx := context.Background()

	key := seatKey(b)

	b.ID = id
	val, err := json.Marshal(b)
	if err != nil {
		return Booking{}, fmt.Errorf("Failed to marshal booking: %v", b)
	}

	res := s.rdb.SetArgs(ctx, key, val, redis.SetArgs{
		Mode: "NX", // Set if does not exist
		TTL:  defaultHoldTTL,
	})
	if res == nil {
		return Booking{}, fmt.Errorf("Error status redis nil")
	}

	slog.Info("Redis status", "Val", res.String())

	ok := res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	res = s.rdb.Set(ctx, sessionKey(id), key, defaultHoldTTL)
	if res == nil {
		return Booking{}, fmt.Errorf("failed to create session")
	}

	return Booking{
		ID:        id,
		MovieID:   b.MovieID,
		SeatID:    b.SeatID,
		UserID:    b.UserID,
		Status:    BookStatusHeld,
		ExpiresAt: now.Add(defaultHoldTTL),
	}, nil
}
