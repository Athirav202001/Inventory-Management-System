package database

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	Username     string    `gorm:"unique;not null"`
	Email        string    `gorm:"unique;not null"`
	PasswordHash string    `gorm:"not null"`
	CreatedDate  time.Time `gorm:"autoCreateTime"`
	UpdatedDate  time.Time `gorm:"autoUpdateTime"`
}

type Product struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductCode  string    `gorm:"unique"`
	ProductName  string
	ProductImage string
	CreatedDate  time.Time `gorm:"autoCreateTime"`
	UpdatedDate  time.Time `gorm:"autoUpdateTime"`
	CreatedUser  uuid.UUID `gorm:"type:uuid"`
	IsFavourite  bool
	Active       bool
	HSNCode      string
	TotalStock   decimal.Decimal `gorm:"type:numeric(20,8);default:0"`
}

type Variant struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProductID uuid.UUID `gorm:"type:uuid;index"`
	Name      string
}

type VariantOption struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	VariantID uuid.UUID `gorm:"type:uuid;index"`
	Value     string
}

type SubVariant struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	ProductID uuid.UUID      `gorm:"type:uuid;index"`
	OptionIDs pq.StringArray `gorm:"type:text[]"`
	SKU       string
	Stock     decimal.Decimal `gorm:"type:numeric(20,8);default:0"`
}

type StockTransaction struct {
	ID              uuid.UUID       `gorm:"type:uuid;primaryKey"`
	ProductID       uuid.UUID       `gorm:"type:uuid;index"`
	SubVariantID    uuid.UUID       `gorm:"type:uuid;index"`
	Quantity        decimal.Decimal `gorm:"type:numeric(20,8)"`
	TransactionType string
	TransactionDate time.Time `gorm:"type:timestamp;not null"`
}

func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
}
