package queue

import (
	"context"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

type RedisQueue struct {
	client *redis.Client
}

func NewRedisQueue(addr string) *RedisQueue {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisQueue{client: rdb}
}

func (q *RedisQueue) Enqueue(queueName string, value string) (int64, error) {
	return q.client.LPush(ctx, queueName, value).Result()
}

func (q *RedisQueue) Dequeue(queueName string) (string, error) {
	return q.client.RPop(ctx, queueName).Result()
}
