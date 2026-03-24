package myredis

import (
	"context"
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"strconv"
	"strings"
	"time"
)

var Rdb *redis.Client

var ctx = context.Background()

func Init() {
	host := viper.GetString("redis.host")
	port := viper.GetInt("redis.port")
	password := viper.GetString("redis.password")
	db := viper.GetInt("redis.db")
	addr := host + ":" + strconv.Itoa(port)

	Rdb = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

}
func SetCaptchaForEmail(email string, captcha string) error {
	key := fmt.Sprintf("captcha:%s", email)
	expire := 2 * time.Minute
	return Rdb.Set(ctx, key, captcha, expire).Err()
}

func CheckCaptchaForEmail(email string, inputCaptcha string) (bool, error) {
	key := fmt.Sprintf("captcha:%s", email)

	storedCaptcha, err := Rdb.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {

			return false, nil
		}

		return false, err
	}

	if strings.EqualFold(storedCaptcha, inputCaptcha) {

		// 验证成功后删除 key
		if err := Rdb.Del(ctx, key).Err(); err != nil {

		} else {

		}
		return true, nil
	}

	return false, nil
}
