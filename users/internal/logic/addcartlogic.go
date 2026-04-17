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

type AddCartLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddCartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCartLogic {
	return &AddCartLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddCartLogic) AddCart(in *users.AddCartRequest) (*users.AddCartResponse, error) {
	// todo: add your logic here and delete this line

	var goodsModel model.Product

	if err := goodsModel.FindProductById(configs.DB, in.GoodsId); err != nil {
		return nil, err
	}
	if goodsModel.ID == 0 {
		return nil, errors.New("商品不存在")
	}
	if !pkg.CartAdd(in.UserId, in.GoodsId, map[string]interface{}{
		"name":     goodsModel.Name,
		"price":    goodsModel.Price,
		"quantity": in.Quantity,
	}) {
		return nil, errors.New("添加购物车失败")
	}
	return &users.AddCartResponse{
		Success: true,
	}, nil
}
