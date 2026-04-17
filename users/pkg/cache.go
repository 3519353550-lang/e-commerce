package pkg

import (
	"context"
	"errors"
	"fmt"
	"time"
	"zgw/ks/e-commerce/users/configs"
)

func CartAdd(userId, goodsId int64, goodsMap map[string]interface{}) bool {
	key := fmt.Sprintf("cart:%v:%v", userId, goodsId)
	configs.Rdb.HMSet(context.Background(), key, goodsMap).Val()
	return true
}

func CartList(userId int64) []string {
	key := fmt.Sprintf("cart:%v:*", userId)
	return configs.Rdb.Keys(context.Background(), key).Val()
}

func Lock(goodsId int64, expire time.Duration) (bool, error) {
	lockKey := fmt.Sprintf("list:%v", goodsId)
	return configs.Rdb.SetNX(context.Background(), lockKey, "1", expire).Result()

}

func UnLock(goodsId int64) error {
	lockKey := fmt.Sprintf("list:%v", goodsId)
	script := `
if redis.call("get", KEYS[1]) == ARGV[1] then
	return redis.call("del", KEYS[1])
else
	return 0
end
`

	res, err := configs.Rdb.Eval(context.Background(), script, []string{lockKey}, "1").Result()
	if err != nil {
		return err
	}
	if i, ok := res.(int64); !ok || i == 0 {
		return errors.New(`解锁失败`)
	}

	return nil
}
