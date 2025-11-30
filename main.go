package main

import (
    "bank-app/account"
    "bank-app/storage"
    "fmt"
    "strconv"
)

func main() {
    storage := storage.NewInMemoryStorage()
    var currentAccount *account.Account

    for {
        fmt.Println("\n=== Банковское приложение ===")
        if currentAccount != nil {
            fmt.Printf("Текущий счет: %s (%s)\n", currentAccount.ID, currentAccount.OwnerName)
        }
        fmt.Println("1. Создать счет")
        fmt.Println("2. Пополнить счет")
        fmt.Println("3. Снять средства")
        fmt.Println("4. Перевести другому счету")
        fmt.Println("5. Просмотреть баланс")
        fmt.Println("6. Получить выписку")
        fmt.Println("7. Выбрать счет")
        fmt.Println("8. Выйти")
        fmt.Print("Выберите опцию: ")

        var choice int
        fmt.Scan(&choice)

        switch choice {
        case 1:
            createAccount(storage)
        case 2:
            depositToAccount(currentAccount)
        case 3:
            withdrawFromAccount(currentAccount)
        case 4:
            transferToAccount(currentAccount, storage)
        case 5:
            showBalance(currentAccount)
        case 6:
            getStatement(currentAccount)
        case 7:
            currentAccount = switchAccount(storage)
        case 8:
            fmt.Println("До свидания!")
            return
        default:
            fmt.Println("Неверная опция")
        }
    }
}

func createAccount(storage storage.Storage) {
    fmt.Print("Введите имя владельца: ")
    var ownerName string
    fmt.Scan(&ownerName)

    account := account.NewAccount(ownerName)

    err := storage.SaveAccount(account)
    if err != nil {
        fmt.Println("Ошибка при создании счета:", err)
        return
    }

    fmt.Printf("Счет создан успешно! ID счета: %s\n", account.ID)
}

func depositToAccount(account *account.Account) {
    if account == nil {
        fmt.Println("Счет не выбран")
        return
    }

    fmt.Print("Введите сумму для пополнения: ")
    var amount float64
    fmt.Scan(&amount)

    err := account.Deposit(amount)
    if err != nil {
        fmt.Println("Ошибка:", err)
        return
    }

    fmt.Printf("Счет пополнен на %.2f. Новый баланс: %.2f\n", amount, account.GetBalance())
}

func withdrawFromAccount(account *account.Account) {
    if account == nil {
        fmt.Println("Счет не выбран")
        return
    }

    fmt.Print("Введите сумму для снятия: ")
    var amount float64
    fmt.Scan(&amount)

    err := account.Withdraw(amount)
    if err != nil {
        fmt.Println("Ошибка:", err)
        return
    }

    fmt.Printf("Со счета снято %.2f. Новый баланс: %.2f\n", amount, account.GetBalance())
}

func transferToAccount(from *account.Account, storage storage.Storage) {
    if from == nil {
        fmt.Println("Счет не выбран")
        return
    }

    fmt.Print("Введите ID счета получателя: ")
    var toID string
    fmt.Scan(&toID)

    to, err := storage.LoadAccount(toID)
    if err != nil {
        fmt.Println("Ошибка:", err)
        return
    }

    fmt.Print("Введите сумму для перевода: ")
    var amount float64
    fmt.Scan(&amount)

    err = from.Transfer(to, amount)
    if err != nil {
        fmt.Println("Ошибка:", err)
        return
    }

    err = storage.SaveAccount(to)
    if err != nil {
        fmt.Println("Ошибка при сохранении счета получателя:", err)
        return
    }

    fmt.Printf("Перевод на сумму %.2f выполнен успешно!\n", amount)
}

func showBalance(account *account.Account) {
    if account == nil {
        fmt.Println("Счет не выбран")
        return
    }

    fmt.Printf("Текущий баланс: %.2f\n", account.GetBalance())
}

func getStatement(account *account.Account) {
    if account == nil {
        fmt.Println("Счет не выбран")
        return
    }

    fmt.Println(account.GetStatement())
}

func switchAccount(storage storage.Storage) *account.Account {
    accounts, err := storage.GetAllAccounts()
    if err != nil {
        fmt.Println("Ошибка при загрузке счетов:", err)
        return nil
    }

    if len(accounts) == 0 {
        fmt.Println("Нет доступных счетов")
        return nil
    }

    fmt.Println("Доступные счета:")
    for i, acc := range accounts {
        fmt.Printf("%d. %s (%s) - Баланс: %.2f\n", 
            i+1, acc.ID, acc.OwnerName, acc.GetBalance())
    }

    fmt.Print("Выберите номер счета: ")
    var choiceStr string
    fmt.Scan(&choiceStr)

    choice, err := strconv.Atoi(choiceStr)
    if err != nil || choice < 1 || choice > len(accounts) {
        fmt.Println("Неверный выбор")
        return nil
    }

    return accounts[choice-1]
}