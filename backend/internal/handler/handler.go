package handler

import (
	"github.com/cattyman919/cinema-booking/internal/booking"
)

type handler struct {
	bookingSvc *booking.Service
}

func NewHandler(bookingSvc *booking.Service) *handler {
	return &handler{
		bookingSvc: bookingSvc,
	}
}
