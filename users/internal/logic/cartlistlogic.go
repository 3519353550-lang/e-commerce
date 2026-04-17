package logic

import (
	"context"
	"strconv"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/pkg"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type CartListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCartListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CartListLogic {
	return &CartListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CartListLogic) CartList(in *users.CartListRequest) (*users.CartListResponse, error) {
	// todo: add your logic here and delete this line

	cartList := pkg.CartList(in.UserId)

	total := 0.0
	var list []*users.CartList
	for _, s2 := range cartList {
		keys := configs.Rdb.HGetAll(l.ctx, s2).Val()

		price, _ := strconv.ParseFloat(keys["price"], 64)
		quantity, _ := strconv.Atoi(keys["quantity"])
		list = append(list, &users.CartList{
			Name:     keys["name"],
			Price:    float32(price),
			Quantity: int64(quantity),
		})
		total += price * float64(quantity)

	}

	return &users.CartListResponse{
		Total:    float32(total),
		CartList: list,
	}, nil
}
