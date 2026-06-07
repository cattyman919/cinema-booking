package booking

import "sync"

type ConcurrentMemoryStore struct {
	sync.RWMutex
	// SeatID (A2) to Booking struct
	bookings map[string]Booking
}

func NewConcurrentMemoryStore() *ConcurrentMemoryStore {
	return &ConcurrentMemoryStore{
		RWMutex:  sync.RWMutex{},
		bookings: make(map[string]Booking, 30),
	}
}

func (s *ConcurrentMemoryStore) Book(b Booking) error {
	s.Lock()
	defer s.Unlock()
	if _, exists := s.bookings[b.SeatID]; exists {
		return ErrSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b

	return nil
}

func (s *ConcurrentMemoryStore) ListBookings(movieID string) []Booking {
	s.RLock()
	defer s.RUnlock()

	result := make([]Booking, 0, len(s.bookings))

	for _, booking := range s.bookings {
		if booking.MovieID == movieID {
			result = append(result, booking)
		}
	}

	return result
}
