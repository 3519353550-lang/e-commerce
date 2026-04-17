// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"zgw/ks/e-commerce/users/users"
	"zgw/ks/e-commerce/users/usersclient"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProductTotalLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProductTotalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProductTotalLogic {
	return &ProductTotalLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProductTotalLogic) ProductTotal(req *types.ProductTotalRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	var Orders []*users.ProductTotal
	for _, total := range req.ProductTotal {
		Orders = append(Orders, &users.ProductTotal{
			Id:       total.Id,
			Quantity: total.Quantity,
		})
	}
	data, err := l.svcCtx.UserRpc.ProductTotal(l.ctx, &usersclient.ProductTotalRequest{
		Products: Orders,
		Address:  req.Address,
	})
	if err != nil {
		return &types.Response{
			Code: 400,
			Msg:  err.Error(),
			Data: nil,
		}, nil
	}

	return &types.Response{
		Code: 200,
		Msg:  "success",
		Data: data,
	}, nil
}
