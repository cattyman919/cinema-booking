package booking

type MemoryStore struct {
	// SeatID (A2) to Booking struct
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: make(map[string]Booking, 30),
	}
}

func (s *MemoryStore) Book(b Booking) error {
	if _, exists := s.bookings[b.SeatID]; exists {
		return ErrSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b

	return nil
}

func (s *MemoryStore) ListBookings(movieID string) []Booking {
	result := make([]Booking, 0, len(s.bookings))

	for _, booking := range s.bookings {
		if booking.MovieID == movieID {
			result = append(result, booking)
		}
	}

	return result
}
