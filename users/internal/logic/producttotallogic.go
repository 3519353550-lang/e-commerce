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

type ProductTotalLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewProductTotalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProductTotalLogic {
	return &ProductTotalLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ProductTotalLogic) ProductTotal(in *users.ProductTotalRequest) (*users.ProductTotalResponse, error) {
	// todo: add your logic here and delete this line

	total := 0.0
	var product model.Product
	for _, pro := range in.Products {

		if err := product.FindProductById(configs.DB, pro.Id); err != nil {
			return nil, err
		}
		if product.ID == 0 {
			return nil, errors.New("商品不存在")
		}
		total += product.Price * float64(pro.Quantity)

	}

	return &users.ProductTotalResponse{
		Total: float32(total),
	}, nil
}
