package booking

type BookingStore interface {
	Book(b Booking) (*Booking, error)
	ListBookings(movieID string) ([]Booking, error)
	ConfirmBooking(sessionID string) (*Booking, error)
	ReleaseBooking(sessionID string) error
}

type Service struct {
	store BookingStore
}

func NewService(store BookingStore) (*Service, error) {
	return &Service{
		store: store,
	}, nil
}

func (s *Service) Book(b Booking) (*Booking, error) {
	return s.store.Book(b)
}

func (s *Service) ListBookings(movieID string) ([]Booking, error) {
	return s.store.ListBookings(movieID)
}

func (s *Service) ConfirmBooking(sessionID string) (*Booking, error) {
	return s.store.ConfirmBooking(sessionID)
}

func (s *Service) ReleaseBooking(sessionID string) error {
	return s.store.ReleaseBooking(sessionID)
}
