package logic

import (
	"context"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type OrderListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOrderListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrderListLogic {
	return &OrderListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *OrderListLogic) OrderList(in *users.OrderListRequest) (*users.OrderListResponse, error) {
	// todo: add your logic here and delete this line

	var list []*users.OrderList

	var OrderList model.Orders

	list = OrderList.OrderList(configs.DB, in.Status, list)
	return &users.OrderListResponse{
		List: list,
	}, nil
}
