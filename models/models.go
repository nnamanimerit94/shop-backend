package models

import (
	"time"

	"gorm.io/gorm"
)

// Role distinguishes buyers from you, the owner.
type Role string

const (
	RoleBuyer Role = "buyer"
	RoleOwner Role = "owner"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"not null" json:"name"`
	ClassNumber  string         `json:"class_number,omitempty"`
	Phone        string         `gorm:"uniqueIndex;not null" json:"phone"`
	PasswordHash string         `gorm:"not null" json:"-"`
	Role         Role           `gorm:"type:varchar(10);default:'buyer'" json:"role"`
	CreditOwed   float64        `gorm:"default:0" json:"credit_owed"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	Orders []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}

type Product struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	Name            string    `gorm:"not null" json:"name"`
	PricePerUnit    float64   `gorm:"not null" json:"price_per_unit"`
	QuantityInStock int       `gorm:"not null;default:0" json:"quantity_in_stock"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PaymentMethod string

const (
	PaymentCash     PaymentMethod = "cash"
	PaymentTransfer PaymentMethod = "transfer"
	PaymentCredit   PaymentMethod = "credit"
)

type OrderStatus string

const (
	StatusPendingReview OrderStatus = "pending_review"
	StatusPaid          OrderStatus = "paid"
	StatusOwing         OrderStatus = "owing"
	StatusRejected      OrderStatus = "rejected"
	StatusSettled       OrderStatus = "settled"
)

type Order struct {
	ID              uint          `gorm:"primaryKey" json:"id"`
	UserID          uint          `gorm:"not null;index" json:"user_id"`
	ReferenceCode   string        `gorm:"uniqueIndex;not null" json:"reference_code"`
	PaymentMethod   PaymentMethod `gorm:"type:varchar(10);not null" json:"payment_method"`
	Status          OrderStatus   `gorm:"type:varchar(20);not null;default:'pending_review'" json:"status"`
	TotalAmount     float64       `gorm:"not null" json:"total_amount"`
	ReceiptImageURL string        `json:"receipt_image_url,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`

	Items []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
}

type OrderItem struct {
	ID                  uint    `gorm:"primaryKey" json:"id"`
	OrderID             uint    `gorm:"not null;index" json:"order_id"`
	ProductID           uint    `gorm:"not null" json:"product_id"`
	Quantity            int     `gorm:"not null" json:"quantity"`
	UnitPriceAtPurchase float64 `gorm:"not null" json:"unit_price_at_purchase"`

	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

// Settings is a single-row table holding site-wide, owner-editable config —
// right now just the payout account details shown to buyers at checkout.
// Only the owner-only admin routes can ever write to this table.
type Settings struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

type CreditLedger struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	OrderID   uint      `gorm:"not null" json:"order_id"`
	Amount    float64   `gorm:"not null" json:"amount"`
	IsSettled bool      `gorm:"default:false" json:"is_settled"`
	CreatedAt time.Time `json:"created_at"`
}
