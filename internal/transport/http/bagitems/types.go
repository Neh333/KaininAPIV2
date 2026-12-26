package bagitems

import "github.com/neh333/KaininAPIV2/internal/model"

type BagItemRequest struct {
	ProductVariantID int64 `json:"productVariantId"`
	Quantity         int64 `json:"quantity"`
}

type BagItemResponse struct {
	BagID    int64           `json:"bagId"`
	BagItems []model.BagLine `json:"bagItems"`
}
