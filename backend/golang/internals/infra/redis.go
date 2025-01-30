package infra

import (
	"context"
	"encoding/json"
	"fmt"
	

   // "github.com/go-redis/redis"
	"github.com/redis/go-redis/v9"
)

type ToCache[T any] struct {
	Data T
}
type Cached[T any] struct {
	Data T
}

 // How it work?
type RedisRepository[T any] interface {
    SetCache(ctx context.Context, data ToCache[T], key string) error
}

type RedisRepositoryImpl struct {}

var Redis *redis.Client
 
func InitRedis(url *redis.Options) {
    fmt.Print("InitRedis", url)
	Redis = redis.NewClient(url)
	val , err := Redis.Ping(context.Background()).Result()
	fmt.Print("Redis Ping", val)
	if err != nil {
		panic(err)
	}

}

// do not marshal string to number 
func SetCache[T any](ctx context.Context, data T , key string) error {
	jsonData, err := json.Marshal(data)
    if err != nil {
        return err
    }
	return Redis.Set(ctx, key, jsonData, 0).Err()
}

func ClearCache(ctx context.Context , keys []string) error {
	return Redis.Del(ctx,keys...).Err()
}


func GetCache[T any](ctx context.Context, key string) (T ,error) {
	cached, err := Redis.Get(ctx, key).Result()
	 
	var toModal T
	if err != nil {
        return toModal,err
    }
	err = json.Unmarshal([]byte(cached), &toModal)
    if err != nil {
        return toModal,err
    }

	return toModal,nil
}