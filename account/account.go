package account

import (
    "fmt"
    "time"
    "bank-app/types"
)

type Account struct {
    ID           string
    OwnerName    string
    Balance      float64
    CreatedAt    time.Time
    Transactions []types.Transaction
}

func NewAccount(ownerName string) *Account {
    return &Account{
        ID:        generateAccountID(),
        OwnerName: ownerName,
        Balance:   0,
        CreatedAt: time.Now(),
    }
}

func generateAccountID() string {
    return fmt.Sprintf("%d", time.Now().UnixNano())
}