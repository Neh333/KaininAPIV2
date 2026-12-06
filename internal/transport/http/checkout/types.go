package checkout

type CheckoutRequest struct {
	Bag           CheckoutBag `json:"bag"`
	PaymentMethod string      `json:"paymentMethod"`
}

type CheckoutBag struct {
	BagID    int64             `json:"bagId"`
	BagItems []CheckoutBagItem `json:"bagItems"`
}

type CheckoutBagItem struct {
	BagItemID        int64 `json:"bagItemId"`
	BagID            int64 `json:"bagId"`
	ProductVariantID int64 `json:"productVariantId"`
	Quantity         int64 `json:"quantity"`
}
