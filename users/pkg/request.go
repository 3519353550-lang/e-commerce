package pkg

type AddOrder struct {
	UserId    int64 `json:"userId"`
	ProductId int64 `json:"productId"`
	Quantity  int64 `json:"quantity"`
}
