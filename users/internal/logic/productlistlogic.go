package logic

import (
	"context"
	"fmt"
	"github.com/olivere/elastic/v7"
	"reflect"
	"zgw/ks/e-commerce/users/configs"

	"zgw/ks/e-commerce/users/internal/svc"
	"zgw/ks/e-commerce/users/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProductListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewProductListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProductListLogic {
	return &ProductListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ProductListLogic) ProductList(in *users.ProductListRequest) (*users.ProductListResponse, error) {
	// todo: add your logic here and delete this line
	boolQuery := elastic.NewBoolQuery()

	if in.Name != "" {
		boolQuery.Must(elastic.NewMatchQuery("name", in.Name))
	}
	if in.Types != 0 {
		boolQuery.Filter(elastic.NewTermQuery("types", in.Types))
	}
	if in.Keyword != "" {
		boolQuery.Must(elastic.NewMatchQuery("name", in.Keyword))
	}

	res, err := configs.Client.
		Search().
		Index("goods").
		Query(boolQuery).
		Do(context.Background())
	if err != nil {
		return nil, err
	}
	var list []*users.ProductList
	var typ *users.ProductList
	for _, item := range res.Each(reflect.TypeOf(typ)) { //从搜索结果中取数据的方法
		t := item.(*users.ProductList)
		fmt.Printf("%#v\n", t)
		list = append(list, t)
	}
	return &users.ProductListResponse{
		Products: list,
	}, nil
}
