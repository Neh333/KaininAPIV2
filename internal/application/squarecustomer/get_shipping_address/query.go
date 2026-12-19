package get_shipping_address

import (
	commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"
	"github.com/neh333/KaininAPIV2/internal/model"
)

type Address = commonDTOs.SquareAddress

type Query struct {
	User model.User
}

type Result struct {
	Address *Address
}
