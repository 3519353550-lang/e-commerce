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

type AliPayLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAliPayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AliPayLogic {
	return &AliPayLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AliPayLogic) AliPay(in *users.AliPayRequest) (*users.AliPayResponse, error) {
	// todo: add your logic here and delete this line

	var order model.Orders

	if err := order.FindOrderByMessage(configs.DB, in.OrdersNo); err != nil {
		return nil, err
	}
	if order.ID == 0 {
		return nil, errors.New("订单不存在")
	}

	pay := pkg.AliPay(in.OrdersNo, float64(order.Total))
	return &users.AliPayResponse{
		Success: true,
		PayUrl:  pay,
	}, nil
}
