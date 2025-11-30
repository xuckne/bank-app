package account

import (
    "sort"
    "strings"
    "time"

    "bank-app/errors"
    "bank-app/types"
    "fmt"
)

type AccountService interface {
    Deposit(amount float64) error
    Withdraw(amount float64) error
    Transfer(to *Account, amount float64) error
    GetBalance() float64
    GetStatement() string
}

func (a *Account) Deposit(amount float64) error {
    if amount <= 0 {
        return errors.ErrInvalidAmount
    }

    a.Balance += amount
    a.Transactions = append(a.Transactions, types.Transaction{
        Type:      types.Deposit,
        Amount:    amount,
        Timestamp: time.Now(),
    })
    return nil
}

func (a *Account) Withdraw(amount float64) error {
    if amount <= 0 {
        return errors.ErrInvalidAmount
    }
    if a.Balance < amount {
        return errors.ErrInsufficientFunds
    }

    a.Balance -= amount
    a.Transactions = append(a.Transactions, types.Transaction{
        Type:      types.Withdraw,
        Amount:    amount,
        Timestamp: time.Now(),
    })
    return nil
}

func (a *Account) Transfer(to *Account, amount float64) error {
    if amount <= 0 {
        return errors.ErrInvalidAmount
    }
    if a.Balance < amount {
        return errors.ErrInsufficientFunds
    }
    if a.ID == to.ID {
        return errors.ErrSameAccountTransfer
    }

    a.Balance -= amount
    to.Balance += amount

    now := time.Now()
    a.Transactions = append(a.Transactions, types.Transaction{
        Type:      types.Transfer,
        Amount:    amount,
        Timestamp: now,
        TargetID:  to.ID,
    })
    to.Transactions = append(to.Transactions, types.Transaction{
        Type:      types.Transfer,
        Amount:    amount,
        Timestamp: now,
        TargetID:  a.ID,
    })
    return nil
}

func (a *Account) GetBalance() float64 {
    return a.Balance
}

func (a *Account) GetStatement() string {
    sb := strings.Builder{}
    sb.WriteString(fmt.Sprintf("Выписка по счету %s\n", a.ID))
    sb.WriteString(fmt.Sprintf("Владелец: %s\n", a.OwnerName))
    sb.WriteString(fmt.Sprintf("Текущий баланс: %.2f\n\n", a.Balance))
    sb.WriteString("История транзакций:\n")

    sort.Slice(a.Transactions, func(i, j int) bool {
        return a.Transactions[i].Timestamp.Before(a.Transactions[j].Timestamp)
    })

    for _, t := range a.Transactions {
        switch t.Type {
        case types.Deposit:
            sb.WriteString(fmt.Sprintf("[%s] +%.2f (Пополнение)\n", 
                t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount))
        case types.Withdraw:
            sb.WriteString(fmt.Sprintf("[%s] -%.2f (Снятие)\n", 
                t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount))
        case types.Transfer:
            if t.TargetID == a.ID {
                sb.WriteString(fmt.Sprintf("[%s] +%.2f (Перевод от %s)\n", 
                    t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount, t.TargetID))
            } else {
                sb.WriteString(fmt.Sprintf("[%s] -%.2f (Перевод к %s)\n", 
                    t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount, t.TargetID))
            }
        }
    }
    return sb.String()
}