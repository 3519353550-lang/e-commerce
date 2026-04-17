package logic

import (
	"context"
	"errors"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type OutPayLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOutPayLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OutPayLogic {
	return &OutPayLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *OutPayLogic) OutPay(in *users.OutPayRequest) (*users.OutPayResponse, error) {
	// todo: add your logic here and delete this line

	var order model.Orders

	if err := order.FindOrderByMessage(configs.DB, in.OrdersNo); err != nil {
		return nil, err
	}
	if order.ID == 0 {
		return nil, errors.New("订单不存在")
	}
	if order.UserId != in.UserId {
		return nil, errors.New("用户ID不匹配")
	}
	var productModel model.Product
	if err := productModel.FindProductById(configs.DB, order.ProductId); err != nil {
		return nil, err
	}
	if productModel.ID == 0 {
		return nil, errors.New("商品不存在")
	}

	var itme []model.OrderItem

	tx := configs.DB.Begin()
	for _, item := range itme {
		productModel.Stock += productModel.Stock + item.Quantity

		if err := tx.Debug().Save(&productModel).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	err := tx.Where("orders_no = ?", in.OrdersNo).Limit(1).Delete(&order).Error

	if err != nil {
		tx.Rollback()
		return nil, err
	}
	tx.Commit()
	return &users.OutPayResponse{
		Success: true,
	}, nil
}
