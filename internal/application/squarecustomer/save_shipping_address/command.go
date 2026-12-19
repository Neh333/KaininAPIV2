package save_shipping_address

import (
	commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"
	"github.com/neh333/KaininAPIV2/internal/model"
)

type Address = commonDTOs.SquareAddress

type Command struct {
	User    model.User
	Address Address
}

type Result struct {
	Address Address
}
