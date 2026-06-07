package booking

type Service struct {
	store BookingStore
}

func NewService(store BookingStore) (*Service, error) {
	return &Service{
		store: store,
	}, nil
}

func (s *Service) Book(b Booking) error {
	return s.store.Book(b)
}

func (s *Service) ListBookings(movieID string) []Booking {
	return s.store.ListBookings(movieID)
}
