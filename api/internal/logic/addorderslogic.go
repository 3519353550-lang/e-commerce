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

type AddOrdersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddOrdersLogic {
	return &AddOrdersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddOrdersLogic) AddOrders(req *types.AddOrdersRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	var list = req.AddOrders
	var Orders []*users.AddOrders

	for _, item := range list {
		Orders = append(Orders, &users.AddOrders{
			UserId:    item.UserId,
			ProductId: item.ProductId,
			Quantity:  item.Quantity,
		})

	}

	data, err := l.svcCtx.UserRpc.AddOrders(l.ctx, &usersclient.AddOrdersRequest{
		Orders:  Orders,
		Address: req.Address,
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
