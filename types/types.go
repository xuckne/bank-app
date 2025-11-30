package types

import "time"

type TransactionType string

const (
    Deposit  TransactionType = "DEPOSIT"
    Withdraw TransactionType = "WITHDRAW"
    Transfer TransactionType = "TRANSFER"
)

type Transaction struct {
    Type      TransactionType
    Amount    float64
    Timestamp time.Time
    TargetID  string
}