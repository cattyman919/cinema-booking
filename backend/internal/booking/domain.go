package booking

import "time"

type BookingStatus string

const (
	BookStatusHeld      BookingStatus = "held"
	BookStatusConfirmed BookingStatus = "confirmed"
)

type Booking struct {
	ID        string
	MovieID   string
	SeatID    string
	UserID    string
	Status    BookingStatus
	ExpiresAt time.Time
}

type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
