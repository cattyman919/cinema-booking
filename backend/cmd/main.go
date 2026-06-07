package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/cattyman919/cinema-booking/internal/adapters/redis"
	"github.com/cattyman919/cinema-booking/internal/booking"
	"github.com/cattyman919/cinema-booking/internal/handler"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

const (
	IDLE_TIMEOUT  = 5 * time.Minute
	READ_TIMEOUT  = 30 * time.Second
	WRITE_TIMEOUT = 10 * time.Minute
)

func main() {

	store := booking.NewRedisStore(redis.NewClient("localhost:6379"))
	bookSvc, err := booking.NewService(store)
	if err != nil {
		log.Fatalln(err)
	}

	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept-Encoding", "Accept", "Authorization"}
	config.AllowCredentials = true

	r.Use(cors.New(config))

	r.StaticFile("/", "./static/index.html")

	h := handler.NewHandler(bookSvc)

	movieGroup := r.Group("/movies")
	{
		movieGroup.GET("", h.GetMovies())
		movieGroup.GET(":movieID/seats", h.GetSeats())
		movieGroup.POST(":movieID/seats/:seatID/hold", h.PostHoldSeat())
	}

	r.PUT("/sessions/:sessionID/confirm", h.PutConfirmSeat())
	r.DELETE("/sessions/:sessionID", h.DeleteReleaseSeat())

	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		IdleTimeout:  IDLE_TIMEOUT,
		ReadTimeout:  READ_TIMEOUT,
		WriteTimeout: WRITE_TIMEOUT,
	}

	slog.Info("Running server on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}

}
