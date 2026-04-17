package logic

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/pkg"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendSmsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendSmsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendSmsLogic {
	return &SendSmsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SendSmsLogic) SendSms(in *users.SendSmsRequest) (*users.SendSmsResponse, error) {
	// todo: add your logic here and delete this line

	result, _ := configs.Rdb.Get(l.ctx, "sms:"+in.Mobile).Int()
	if result >= 3 {
		return nil, fmt.Errorf("短信发送次数超过3次")
	}
	code := rand.Intn(900000) + 100000

	pkg.SendSms(in.Mobile, strconv.Itoa(code))

	configs.Rdb.Set(l.ctx, in.Mobile, code, time.Minute*5)

	val := configs.Rdb.Incr(l.ctx, "sms:"+in.Mobile).Val()

	if val == 0 {
		configs.Rdb.Expire(l.ctx, "sms:"+in.Mobile, time.Minute*1)
	}

	return &users.SendSmsResponse{
		Success: true,
	}, nil
}
