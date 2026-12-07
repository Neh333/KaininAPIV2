package bagitems

type addBagItemRequest struct {
	UserID           *int64 `json:"userId"` // Optional: If provided, the bag item will be associated with this user.
	ProductVariantID int64  `json:"productVariantId"`
	Quantity         int64  `json:"quantity"`
	SessionID        string `json:"sessionId"`
	IsGuestBag       bool   `json:"isUserBag"`
}
