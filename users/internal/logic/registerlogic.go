package logic

import (
	"context"
	"errors"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"
	"zgw/ks/e-commerce/users/pkg"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *users.RegisterRequest) (*users.RegisterResponse, error) {
	// todo: add your logic here and delete this line
	code := configs.Rdb.Get(l.ctx, in.Mobile).Val()

	if code != in.Code {
		return nil, errors.New("验证码错误")
	}
	var user model.User
	configs.DB.Where("mobile = ?", in.Mobile).Limit(1).Find(&user)
	if user.ID > 0 {
		return nil, errors.New("手机号已注册")
	}
	user = model.User{
		//Model:    gorm.Model{},
		Mobile:   in.Mobile,
		Password: pkg.MD5(in.Password),
	}
	err := configs.DB.Create(&user).Error
	if err != nil {
		return nil, errors.New("注册失败")
	}
	return &users.RegisterResponse{
		Success: true,
	}, nil
}
