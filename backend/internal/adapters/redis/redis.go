package redis

import (
	"context"
	"log"
	"log/slog"

	goredis "github.com/redis/go-redis/v9"
)

func NewClient(addr string) *goredis.Client {
	rdb := goredis.NewClient(&goredis.Options{
		Addr: addr,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis piing: %v", err)
	}
	slog.Info("Redis Connected", "Addr", addr)
	return rdb
}
