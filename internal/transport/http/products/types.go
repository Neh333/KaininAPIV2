package products

type ProductRequest struct {
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	SquareID    string  `json:"squareId"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	ImageURI    string  `json:"imageUri"`
}

type ProductPatchRequest struct {
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	SquareID    *string  `json:"squareId,omitempty"`
	Name        *string  `json:"name,omitempty"`
	Category    *string  `json:"category,omitempty"`
	ImageURI    *string  `json:"imageUri,omitempty"`
}

type ProductResponse struct {
	ProductID   int64   `json:"productId"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	SquareID    string  `json:"squareId"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	ImageURI    string  `json:"imageUri"`
}

type ListResponse struct {
	Items  []ProductResponse `json:"items"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}
