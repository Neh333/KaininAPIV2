package bagitems

type addBagItemRequest struct {
	BagID            *int64 `json:"bagId"` // Optional: If provided, the bag item will be added to this bag.
	ProductVariantID int64  `json:"productVariantId"`
	Quantity         int64  `json:"quantity"`
	SessionID        string `json:"sessionId"`
	IsGuestBag       bool   `json:"isUserBag"`
}
