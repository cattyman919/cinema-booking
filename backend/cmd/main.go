package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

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
	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept-Encoding", "Accept", "Authorization"}
	config.AllowCredentials = true

	r.Use(cors.New(config))

	r.GET("/movies", handler.GetMovies())
	r.StaticFile("/", "./static/index.html")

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
