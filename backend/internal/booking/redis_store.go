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
	// Clear all data first everytime we connect
	rdb.FlushAll(context.Background())
	return &RedisStore{
		rdb: rdb,
	}
}

func sessionKey(id string) string {
	return fmt.Sprintf("session:%s", id)
}

func (s *RedisStore) ConfirmBooking(sessionID string) (*Booking, error) {
	key := sessionKey(sessionID)
	ctx := context.Background()

	res := s.rdb.Get(ctx, key)
	if res == nil {
		return nil, fmt.Errorf("failed to get session value")
	}

	seatKey := res.Val()

	pipe := s.rdb.Pipeline()

	pipe.Persist(ctx, seatKey)
	pipe.Persist(ctx, sessionID)

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	slog.Info("Persist Session", "ID", sessionID)

	res = s.rdb.Get(ctx, seatKey)

	session, err := parseSession(res.Val())
	if err != nil {
		return nil, err
	}

	return session, nil
}

func (s *RedisStore) ReleaseBooking(sessionID string) error {
	key := sessionKey(sessionID)
	ctx := context.Background()

	res := s.rdb.Get(ctx, key)
	if res == nil {
		return fmt.Errorf("failed to get session value")
	}

	seatKey := res.Val()

	pipe := s.rdb.Pipeline()

	pipe.Del(ctx, seatKey)
	pipe.Del(ctx, sessionID)

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return err
	}

	slog.Info("Deleted Session", "ID", sessionID)

	return nil
}

func (s *RedisStore) Book(b Booking) (*Booking, error) {
	session, err := s.hold(b)
	if err != nil {
		return nil, err
	}

	slog.Info("Session Booked", "Session", session)

	return &session, nil
}

func (s *RedisStore) ListBookings(movieID string) ([]Booking, error) {
	pattern := fmt.Sprintf("seat:%s:*", movieID)
	var sessions []Booking

	ctx := context.Background()

	iter := s.rdb.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		val, err := s.rdb.Get(ctx, iter.Val()).Result()
		if err != nil {
			return nil, err
		}

		session, err := parseSession(val)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, *session)
	}

	return sessions, nil
}

func parseSession(bookingJson string) (*Booking, error) {
	var b Booking
	if err := json.Unmarshal([]byte(bookingJson), &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func seatKey(b Booking) string {
	return fmt.Sprintf("seat:%s:%s", b.MovieID, b.SeatID)
}

func (s *RedisStore) hold(b Booking) (Booking, error) {
	id := uuid.New().String()
	now := time.Now()

	ctx := context.Background()

	seatKey := seatKey(b)

	b.ID = id
	val, err := json.Marshal(b)
	if err != nil {
		return Booking{}, fmt.Errorf("Failed to marshal booking: %v", b)
	}

	res := s.rdb.SetArgs(ctx, seatKey, val, redis.SetArgs{
		Mode: "NX", // Set if does not exist
		TTL:  defaultHoldTTL,
	})
	if res == nil {
		return Booking{}, fmt.Errorf("Error status redis nil")
	}

	ok := res.Val() == "OK"
	if !ok {
		return Booking{}, ErrSeatAlreadyBooked
	}

	res = s.rdb.Set(ctx, sessionKey(id), seatKey, defaultHoldTTL)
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
