package booking

import "fmt"

var (
	ErrSeatAlreadyBooked error = fmt.Errorf("Seat already taken")
)
