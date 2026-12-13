package save_shipping_address

import "errors"

var ErrAddressMissing = errors.New("Square did not return the saved shipping address")
