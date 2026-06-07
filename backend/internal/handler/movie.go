package handler

import (
	"github.com/cattyman919/cinema-booking/pkg/response"
	"github.com/gin-gonic/gin"
)

type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}

func (h *handler) GetMovies() gin.HandlerFunc {
	movies := []movieResponse{
		{ID: "inception", Title: "Inception", Rows: 5, SeatsPerRow: 8},
		{ID: "dune", Title: "Dune: Part Two", Rows: 4, SeatsPerRow: 6},
	}

	return func(c *gin.Context) {
		response.OK(c, movies)
	}
}
