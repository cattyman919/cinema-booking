package handler

import (
	"errors"
	"log/slog"
	"time"

	"github.com/cattyman919/cinema-booking/internal/booking"
	"github.com/cattyman919/cinema-booking/pkg/response"
	"github.com/gin-gonic/gin"
)

type seatResponse struct {
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Booked    bool   `json:"booked"`
	Confirmed bool   `json:"confirmed"`
}

func (h *handler) GetSeats() gin.HandlerFunc {
	return func(c *gin.Context) {
		movieID := c.Param("movieID")
		if movieID == "" {
			response.BadRequest(c, "BAD REQUEST", "Missing :movieID in path URL")
			return
		}
		bookings, err := h.bookingSvc.ListBookings(movieID)
		if err != nil {
			response.InternalServerError(c, err.Error())
			return
		}
		res := make([]seatResponse, len(bookings))

		for _, book := range bookings {
			seat := seatResponse{
				SeatID:    book.SeatID,
				UserID:    book.UserID,
				Booked:    true,
				Confirmed: book.Status == booking.BookStatusConfirmed,
			}
			slog.Info("book", "seat", seat)
			res = append(res, seat)
		}

		response.OK(c, res)
	}
}

func (h *handler) PostHoldSeat() gin.HandlerFunc {
	type holdSeatRequest struct {
		UserID string `json:"user_id"`
	}

	type holdSeatResponse struct {
		SessionID string `json:"session_id"`
		MovieID   string `json:"movie_id"`
		SeatID    string `json:"seat_id"`
		ExpiresAt string `json:"expires_at"`
	}

	return func(c *gin.Context) {

		movieID := c.Param("movieID")
		seatID := c.Param("seatID")
		if movieID == "" || seatID == "" {
			response.BadRequest(c, "BAD REQUEST", "Missing :movieID or :seatID in path URL")
			return
		}

		var req holdSeatRequest
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			response.BadRequest(c, "MISSING PAYLOAD", "Missing user_id")
			return
		}

		b := booking.Booking{
			SeatID:  seatID,
			MovieID: movieID,
			UserID:  req.UserID,
			Status:  booking.BookStatusEmpty,
		}

		session, err := h.bookingSvc.Book(b)
		if err != nil {
			if errors.Is(err, booking.ErrSeatAlreadyBooked) {
				response.NoContent(c)
			} else {
				response.InternalServerError(c, err.Error())
			}
			return
		}

		response.OK(c, holdSeatResponse{
			SessionID: session.ID,
			MovieID:   session.MovieID,
			SeatID:    session.SeatID,
			ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
		})
	}
}

func (h *handler) PutConfirmSeat() gin.HandlerFunc {
	type confirmSeatRequest struct {
		UserID string `json:"user_id"`
	}

	type confirmSeatResponse struct {
		UserID    string                `json:"user_id"`
		MovieID   string                `json:"movie_id"`
		SessionID string                `json:"session_id"`
		Status    booking.BookingStatus `json:"status"`
	}

	return func(c *gin.Context) {
		sessionID := c.Param("sessionID")
		if sessionID == "" {
			response.BadRequest(c, "BAD_REQUEST", "sessionID empty")
			return
		}

		var req confirmSeatRequest
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			response.BadRequest(c, "BAD_REQUEST", "Failed to confirm booking")
			return
		}

		session, err := h.bookingSvc.ConfirmBooking(sessionID)
		if err != nil {
			response.InternalServerError(c, "Failed to confirm booking")
			return
		}

		response.OK(c, confirmSeatResponse{
			SessionID: session.ID,
			MovieID:   session.MovieID,
			UserID:    session.UserID,
			Status:    session.Status,
		})
	}
}

func (h *handler) DeleteReleaseSeat() gin.HandlerFunc {
	type releaseSeatRequest struct {
		UserID string `json:"user_id"`
	}

	return func(c *gin.Context) {
		sessionID := c.Param("sessionID")
		if sessionID == "" {
			response.BadRequest(c, "BAD_REQUEST", "sessionID empty")
			return
		}
		var req releaseSeatRequest
		if err := c.ShouldBindBodyWithJSON(&req); err != nil {
			response.BadRequest(c, "BAD_REQUEST", "Failed to confirm booking")
			return
		}

		if err := h.bookingSvc.ReleaseBooking(sessionID); err != nil {
			response.InternalServerError(c, "Failed to release booking")
			return
		}

		response.NoContent(c)
	}
}
