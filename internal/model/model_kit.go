package model

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"time"
)

type BagItem struct {
	BagID            int64 `gorm:"column:BagID;type:int;primaryKey"`
	ProductVariantID int64 `gorm:"column:ProductVariantID;type:int;primaryKey"`
	Quantity         int64 `gorm:"column:Quantity;type:int"`
}

func (BagItem) TableName() string {
	return "BagItems"
}

// BagOwner identifies a bag by account, or by session ID for guests.
type BagOwner struct {
	UserID    int64
	SessionID string
}

// BagLine is a bag item with the details needed to display it.
type BagLine struct {
	ProductVariantID int64   `json:"productVariantId" gorm:"column:ProductVariantID"`
	Quantity         int64   `json:"quantity" gorm:"column:Quantity"`
	ProductID        int64   `json:"productId" gorm:"column:ProductID"`
	ProductName      string  `json:"productName" gorm:"column:ProductName"`
	ImageURI         string  `json:"imageUri" gorm:"column:ImageURI"`
	OptionType       string  `json:"optionType" gorm:"column:OptionType"`
	OptionValue      string  `json:"optionValue" gorm:"column:OptionValue"`
	Price            float64 `json:"price" gorm:"column:Price"`
}

// ProductVariant is a variation of one product with its option names.
type ProductVariant struct {
	ProductVariationID int64   `gorm:"column:ProductVariationID"`
	OptionType         string  `gorm:"column:OptionType"`
	OptionValue        string  `gorm:"column:OptionValue"`
	Price              float64 `gorm:"column:Price"`
	Available          int64   `gorm:"column:Available"`
	Allocated          int64   `gorm:"column:Allocated"`
}

type Bag struct {
	BagID     int64     `gorm:"column:BagID;primaryKey;autoIncrement"`
	UserID    int64     `gorm:"column:UserID"`
	SessionID string    `gorm:"column:SessionID"`
	CreatedAt time.Time `gorm:"column:CreatedAt"`
	UpdatedAt time.Time `gorm:"column:UpdatedAt"`
}

type LoginMethod struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement"`
	SupertokensUserID string    `gorm:"column:supertokens_user_id"`
	Provider          string    `gorm:"column:provider"`
	ProviderUserID    string    `gorm:"column:provider_user_id"`
	Email             string    `gorm:"column:email"`
	CreatedAt         time.Time `gorm:"column:created_at"`
}

type NewsletterSubscription struct {
	ID             string    `gorm:"column:Id;primaryKey"`
	Email          string    `gorm:"column:Email"`
	Token          string    `gorm:"column:Token"`
	CreatedAtUtc   time.Time `gorm:"column:CreatedAtUtc"`
	Confirmed      bool      `gorm:"column:Confirmed"`
	ConfirmedAtUtc time.Time `gorm:"column:ConfirmedAtUtc"`
}

func (OptionType) TableName() string       { return "OptionTypes" }
func (OptionValue) TableName() string      { return "OptionValues" }
func (ProductOption) TableName() string    { return "ProductOptions" }
func (ProductVariation) TableName() string { return "ProductVariations" }

type OptionType struct {
	OptionTypeID   int64  `gorm:"column:OptionTypeID;primaryKey;autoIncrement"`
	OptionTypeName string `gorm:"column:OptionTypeName"`
}

type OptionValue struct {
	OptionValueID   int64  `gorm:"column:OptionValueID;primaryKey;autoIncrement"`
	OptionTypeID    int64  `gorm:"column:OptionTypeID"`
	OptionValueName string `gorm:"column:OptionValueName"`
}

type OrderItem struct {
	OrderItemID      int64   `gorm:"column:OrderItemID;primaryKey;autoIncrement"`
	OrderID          int64   `gorm:"column:OrderID"`
	Quantity         int64   `gorm:"column:Quantity"`
	UnitPrice        float64 `gorm:"column:UnitPrice"`
	ProductVariantID *int64  `gorm:"column:ProductVariantID;type:int"`
}

func (OrderItem) TableName() string { return "OrderItems" }

type Order struct {
	OrderID                 int64     `gorm:"column:OrderID;primaryKey;autoIncrement"`
	CustomerID              int64     `gorm:"column:CustomerID"`
	OrderStatusID           int64     `gorm:"column:OrderStatusID"`
	ExpectedArrivalDate     time.Time `gorm:"column:ExpectedArrival"`
	OrderDate               time.Time `gorm:"column:OrderDate"`
	Amount                  float64   `gorm:"column:Amount"`
	SquareID                string    `gorm:"column:SquareID"` // Square payment ID
	SquareCustomerProfileID string    `gorm:"column:SquareCustomerProfileID"`
	EasyPostShipmentID      string    `gorm:"column:EasyPostShipmentID;not null"`
}

type OrderStatus struct {
	OrderStatusID   int64  `gorm:"column:OrderStatusID;primaryKey;autoIncrement"`
	OrderStatusName string `gorm:"column:OrderStatusName"`
	Description     string `gorm:"column:Description"`
}

func (OrderStatus) TableName() string { return "OrderStatus" }

type Return struct {
	ReturnID           int64   `gorm:"column:ReturnID;primaryKey"`
	OrderID            int64   `gorm:"column:OrderID"`
	OrderStatusID      int64   `gorm:"column:OrderStatusID"`
	EasyPostShipmentID int64   `gorm:"column:EasyPostShipmentID"`
	Amount             float64 `gorm:"column:Amount"`
}

type ReturnItem struct {
	ReturnItemID int64 `gorm:"column:ReturnItemID;primaryKey;autoIncrement"`
	ReturnID     int64 `gorm:"column:ReturnID"`
	OrderItemID  int64 `gorm:"column:OrderItemID"`
}

type ProductOption struct {
	ProductOptionID int64 `gorm:"column:ProductOptionID;primaryKey;autoIncrement"`
	ProductID       int64 `gorm:"column:ProductID"`
	OptionValueID   int64 `gorm:"column:OptionValueID"`
	StockQuantity   int64 `gorm:"column:StockQuantity"`
}

type Product struct {
	ProductID   int64   `gorm:"column:ProductID;primaryKey;autoIncrement"`
	Description string  `gorm:"column:Description"`
	Price       float64 `gorm:"column:Price"`
	SquareID    string  `gorm:"column:SquareID"`
	Name        string  `gorm:"column:Name"`
	Category    string  `gorm:"column:Category"`
	ImageURI    string  `gorm:"column:image_uri"`
}

type Role struct {
	RoleID   int64  `gorm:"column:RoleID;primaryKey;autoIncrement"`
	RoleName string `gorm:"column:RoleName"`
}

type User struct {
	UserID                  int64     `gorm:"column:UserID;primaryKey;autoIncrement"`
	Email                   string    `gorm:"column:Email"`
	FirstName               string    `gorm:"column:FirstName"`
	LastName                string    `gorm:"column:LastName"`
	IsAdmin                 bool      `gorm:"column:IsAdmin"`
	PhoneNumber             string    `gorm:"column:PhoneNumber"`
	CreatedAt               time.Time `gorm:"column:CreatedAt"`
	RoleID                  int64     `gorm:"column:RoleID"`
	SignupMethod            string    `gorm:"column:SignupMethod"`
	PhoneVerified           bool      `gorm:"column:PhoneVerified"`
	LastLogin               time.Time `gorm:"column:LastLogin"`
	SupertokensUserID       string    `gorm:"column:supertokens_user_id"`
	SquareCustomerProfileID *string   `gorm:"column:SquareCustomerProfileID"`
}

// NullString is a helper wrapper around sql.NullString that handles the null case of the value when marshalling to JSON.
type NullString sql.NullString

// Scan implements the sql.Scanner interface so database/sql can scan NULLs and strings into this type.
func (ns *NullString) Scan(value any) error {
	var s sql.NullString
	if err := s.Scan(value); err != nil {
		return err
	}
	*ns = NullString(s)
	return nil
}

// Value implements the driver.Valuer interface so this type can be used in query parameters.
func (ns NullString) Value() (driver.Value, error) {
	s := sql.NullString(ns)
	if !s.Valid {
		return nil, nil
	}
	return s.String, nil
}

func (ns NullString) MarshalJSON() ([]byte, error) {
	if ns.Valid {
		return json.Marshal(ns.String)
	}
	return json.Marshal(nil)
}

func (ns *NullString) UnmarshalJSON(b []byte) error {
	var s *string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s != nil {
		ns.Valid = true
		ns.String = *s
	} else {
		ns.Valid = false
	}
	return nil
}

// NullInt64 is a helper wrapper around sql.NullInt64 that handles the null case of the value when marshalling to JSON.
type NullInt64 sql.NullInt64

// Scan implements the sql.Scanner interface so database/sql can scan NULLs and integers into this type.
func (ni *NullInt64) Scan(value any) error {
	var i sql.NullInt64
	if err := i.Scan(value); err != nil {
		return err
	}
	*ni = NullInt64(i)
	return nil
}

// Value implements the driver.Valuer interface so this type can be used in query parameters.
func (ni NullInt64) Value() (driver.Value, error) {
	i := sql.NullInt64(ni)
	if !i.Valid {
		return nil, nil
	}
	return i.Int64, nil
}

func (ni NullInt64) MarshalJSON() ([]byte, error) {
	if ni.Valid {
		return json.Marshal(ni.Int64)
	}
	return json.Marshal(nil)
}

func (ni *NullInt64) UnmarshalJSON(b []byte) error {
	var s *int64
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	if s != nil {
		ni.Valid = true
		ni.Int64 = *s
	} else {
		ni.Valid = false
	}
	return nil
}
