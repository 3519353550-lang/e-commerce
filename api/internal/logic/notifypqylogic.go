// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"net/http"
	"zgw/ks/e-commerce/users/configs"
	"zgw/ks/e-commerce/users/model"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type NotifyPqyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewNotifyPqyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *NotifyPqyLogic {
	return &NotifyPqyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *NotifyPqyLogic) NotifyPqy(r *http.Request) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	r.ParseForm()

	TradeStatus := r.Form.Get("trade_status")
	OutTradeNo := r.Form.Get("out_trade_no")
	if TradeStatus != "TRADE_SUCCESS" {
		return &types.Response{
			Msg:  "交易失败",
			Data: nil,
			Code: 500,
		}, nil
	}

	if OutTradeNo != "" {
		var order model.Orders
		configs.DB.Where("orders_no = ?", OutTradeNo).Limit(1).Find(&order)
		if order.ID == 0 {
			return &types.Response{
				Msg:  "订单不存在",
				Data: nil,
				Code: 500,
			}, nil
		}
		order.Status = 2
		configs.DB.Save(&order)
	}
	return
}
