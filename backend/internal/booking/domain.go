package booking

import "time"

type BookingStatus string

const (
	BookStatusEmpty     BookingStatus = "empty"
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
