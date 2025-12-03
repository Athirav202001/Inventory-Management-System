package main

// import (
// 	"github.com/google/uuid"
// 	"golang.org/x/crypto/bcrypt"
// )

// type User struct {
// 	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
// 	Email    string    `gorm:"unique;not null"`
// 	Password string    `gorm:"not null"`
// }

// func CheckPasswordHash(password, hash string) bool {
// 	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
// 	return err == nil
// }

// func HashPassword(password string) (string, error) {
// 	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
// 	return string(bytes), err
// }
