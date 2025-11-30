# Банковское приложение Торговцева ИС-323 🏦

---
- первые строки кода импортируют главный пакет кода main

**package main**

**import (**
<br>**"bank-app/account"**
<br>**"bank-app/storage"**
<br>**"fmt"**
<br>**"strconv"**
**)**

- далее происходит импорт компонентов:
1. bank-app/account - пакет для работы со счетами
2. bank-app/storage - пакет для работы с хранилищем
3. fmt - ввод/вывод
4. strconv - преобразование строк
---

**func main()**
- объявление главной функции
---

**storage := storage.NewInMemoryStorage()**
<br>**var currentAccount *account.Account**
- создание хранилища в памяти и переменной для текущего счета
---

**for {**
- бесконечный цикл для работы меню
---

**fmt.Println("\n=== Банковское приложение ===")**
<br>**if currentAccount != nil {**
<br>**fmt.Printf("Текущий счет: %s (%s)\n", currentAccount.ID, currentAccount.OwnerName)**
<br>**}**
<br>**fmt.Println("1. Создать счет")**
<br>**fmt.Println("2. Пополнить счет")**
<br>**fmt.Println("3. Снять средства")**
<br>**fmt.Println("4. Перевести другому счету")**
<br>**fmt.Println("5. Просмотреть баланс")**
<br>**fmt.Println("6. Получить выписку")**
<br>**fmt.Println("7. Сменить счет")**
<br>**fmt.Println("8. Выйти")**
<br>**fmt.Print("Выберите опцию: ")**

- вывод заголовка приложения и информации о текущем счете
- вывод меню с доступными операциями
- запрос выбора опции от пользователя
---

**var choice int**
<br>**fmt.Scan(&choice)**
- чтение выбора пользователя
---

**switch choice {**
- оператор выбора команд
---

**case 1:**
<br>**createAccount(storage)**
- обработка команды создания счета и вызов соответствующей функции
---

**func createAccount(storage storage.Storage) {**
- объявление функции создания счета
---

**fmt.Print("Введите имя владельца: ")**
<br>**var ownerName string**
<br>**fmt.Scan(&ownerName)**
- запрос имени владельца и чтение ввода
---

**account := account.NewAccount(ownerName)**
- создание нового счета с помощью конструктора
---

**err := storage.SaveAccount(account)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка при создании счета:", err)**
<br>**return**
<br>**}**
- сохранение счета в хранилище и обработка возможной ошибки
---

**fmt.Printf("Счет создан успешно! ID счета: %s\n", account.ID)**
- вывод сообщения об успешном создании счета с его ID
---

**case 2:**
<br>**depositToAccount(currentAccount)**
- обработка команды пополнения счета
---

**func depositToAccount(account *account.Account) {**
- объявление функции пополнения счета
---

**if account == nil {**
<br>**fmt.Println("Счет не выбран")**
<br>**return**
<br>**}**
- проверка выбран ли счет, если нет - вывод сообщения и выход
---

**fmt.Print("Введите сумму для пополнения: ")**
<br>**var amount float64**
<br>**fmt.Scan(&amount)**
- запрос суммы пополнения и чтение ввода
---

**err := account.Deposit(amount)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка:", err)**
<br>**return**
<br>**}**
- вызов метода пополнения счета и обработка ошибки
---

**fmt.Printf("Счет пополнен на %.2f. Новый баланс: %.2f\n", amount, account.GetBalance())**
- вывод сообщения об успешном пополнении и новом балансе
---

**case 3:**
<br>**withdrawFromAccount(currentAccount)**
- обработка команды снятия средств
---

**func withdrawFromAccount(account *account.Account) {**
- объявление функции снятия средств
---

**if account == nil {**
<br>**fmt.Println("Счет не выбран")**
<br>**return**
<br>**}**
- проверка выбран ли счет
---

**fmt.Print("Введите сумму для снятия: ")**
<br>**var amount float64**
<br>**fmt.Scan(&amount)**
- запрос суммы снятия
---

**err := account.Withdraw(amount)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка:", err)**
<br>**return**
<br>**}**
- вызов метода снятия и обработка ошибки
---

**fmt.Printf("Со счета снято %.2f. Новый баланс: %.2f\n", amount, account.GetBalance())**
- вывод сообщения об успешном снятии и новом балансе
---

**case 4:**
<br>**transferToAccount(currentAccount, storage)**
- обработка команды перевода другому счету
---

**func transferToAccount(from *account.Account, storage storage.Storage) {**
- объявление функции перевода
---

**if from == nil {**
<br>**fmt.Println("Счет не выбран")**
<br>**return**
<br>**}**
- проверка выбран ли счет-отправитель
---

**fmt.Print("Введите ID счета получателя: ")**
<br>**var toID string**
<br>**fmt.Scan(&toID)**
- запрос ID счета получателя
---

**to, err := storage.LoadAccount(toID)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка:", err)**
<br>**return**
<br>**}**
- загрузка счета получателя из хранилища и обработка ошибки
---

**fmt.Print("Введите сумму для перевода: ")**
<br>**var amount float64**
<br>**fmt.Scan(&amount)**
- запрос суммы перевода
---

**err = from.Transfer(to, amount)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка:", err)**
<br>**return**
<br>**}**
- вызов метода перевода и обработка ошибки
---

**err = storage.SaveAccount(to)**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка при сохранении счета получателя:", err)**
<br>**return**
<br>**}**
- сохранение счета получателя (обновленного) и обработка ошибки
---

**fmt.Printf("Перевод на сумму %.2f выполнен успешно!\n", amount)**
- вывод сообщения об успешном переводе
---

**case 5:**
<br>**showBalance(currentAccount)**
- обработка команды просмотра баланса
---

**func showBalance(account *account.Account) {**
- объявление функции показа баланса
---

**if account == nil {**
<br>**fmt.Println("Счет не выбран")**
<br>**return**
<br>**}**
- проверка выбран ли счет
---

**fmt.Printf("Текущий баланс: %.2f\n", account.GetBalance())**
- вывод текущего баланса
---

**case 6:**
<br>**getStatement(currentAccount)**
- обработка команды получения выписки
---

**func getStatement(account *account.Account) {**
- объявление функции получения выписки
---

**if account == nil {**
<br>**fmt.Println("Счет не выбран")**
<br>**return**
<br>**}**
- проверка выбран ли счет
---

**fmt.Println(account.GetStatement())**
- вывод выписки по счету
---

**case 7:**
<br>**currentAccount = switchAccount(storage)**
- обработка команды смены счета
---

**func switchAccount(storage storage.Storage) *account.Account {**
- объявление функции смены счета
---

**accounts, err := storage.GetAllAccounts()**
<br>**if err != nil {**
<br>**fmt.Println("Ошибка при загрузке счетов:", err)**
<br>**return nil**
<br>**}**
- получение всех счетов из хранилища и обработка ошибки
---

**if len(accounts) == 0 {**
<br>**fmt.Println("Нет доступных счетов")**
<br>**return nil**
<br>**}**
- проверка наличия счетов
---

**fmt.Println("Доступные счета:")**
<br>**for i, acc := range accounts {**
<br>**fmt.Printf("%d. %s (%s) - Баланс: %.2f\n", i+1, acc.ID, acc.OwnerName, acc.GetBalance())**
<br>**}**
- вывод списка доступных счетов с их ID, владельцем и балансом
---

**fmt.Print("Выберите номер счета: ")**
<br>**var choiceStr string**
<br>**fmt.Scan(&choiceStr)**
- запрос номера счета из списка
---

**choice, err := strconv.Atoi(choiceStr)**
<br>**if err != nil || choice < 1 || choice > len(accounts) {**
<br>**fmt.Println("Неверный выбор")**
<br>**return nil**
<br>**}**
- преобразование строки в число и проверка на корректность выбора
---

**return accounts[choice-1]**
- возврат выбранного счета
---

**case 8:**
<br>**fmt.Println("До свидания!")**
<br>**return**
- обработка команды выхода: прощальное сообщение и выход из программы
---

**default:**
<br>**fmt.Println("Неверная опция")**
- обработка неверного выбора опции
---
- конец блока switch, конец цикла, конец функции main


# errors/errors.go 🚨

---
- файл содержит кастомные ошибки для банковского приложения

**package errors**

**import "errors"**

- импорт пакета errors для создания кастомных ошибок
---

**var (**
<br>**ErrInsufficientFunds    = errors.New("недостаточно средств на счете")**
<br>**ErrInvalidAmount        = errors.New("некорректная сумма (отрицательная или нулевая)")**
<br>**ErrAccountNotFound      = errors.New("счет не найден")**
<br>**ErrSameAccountTransfer  = errors.New("попытка перевода на тот же счёт")**
**)**

- объявление кастомных ошибок с помощью errors.New():
1. ErrInsufficientFunds - ошибка недостатка средств
2. ErrInvalidAmount - ошибка неверной суммы
3. ErrAccountNotFound - ошибка ненайденного счета
4. ErrSameAccountTransfer - ошибка перевода на тот же счет
---

# types/types.go 📊

---
- файл содержит типы данных для транзакций

**package types**

**import "time"**

- импорт пакета time для работы с временными метками
---

**type TransactionType string**

- объявление типа TransactionType как строки
---

**const (**
<br>**Deposit  TransactionType = "DEPOSIT"**
<br>**Withdraw TransactionType = "WITHDRAW"**
<br>**Transfer TransactionType = "TRANSFER"**
**)**

- объявление констант типов транзакций:
1. Deposit - пополнение счета
2. Withdraw - снятие средств
3. Transfer - перевод между счетами
---

**type Transaction struct {**
<br>**Type      TransactionType**
<br>**Amount    float64**
<br>**Timestamp time.Time**
<br>**TargetID  string**
**}**

- структура Transaction для хранения информации о транзакции:
1. Type - тип транзакции
2. Amount - сумма транзакции
3. Timestamp - временная метка
4. TargetID - ID целевого счета (для переводов)
---

# account/account.go 🏦

---
- файл содержит структуру банковского счета

**package account**

**import (**
<br>**"fmt"**
<br>**"time"**
<br>**"bank-app/types"**
**)**

- импорт компонентов:
1. fmt - форматирование строк
2. time - работа со временем
3. bank-app/types - пользовательские типы данных
---

**type Account struct {**
<br>**ID           string**
<br>**OwnerName    string**
<br>**Balance      float64**
<br>**CreatedAt    time.Time**
<br>**Transactions []types.Transaction**
**}**

- структура Account для хранения информации о счете:
1. ID - уникальный идентификатор счета
2. OwnerName - имя владельца счета
3. Balance - текущий баланс
4. CreatedAt - дата создания счета
5. Transactions - история транзакций
---

**func NewAccount(ownerName string) *Account {**
- объявление конструктора для создания нового счета
---

**return &Account{**
<br>**ID:        generateAccountID(),**
<br>**OwnerName: ownerName,**
<br>**Balance:   0,**
<br>**CreatedAt: time.Now(),**
<br>**}**

- создание нового экземпляра Account с:
1. автоматической генерацией ID
2. переданным именем владельца
3. нулевым балансом
4. текущим временем создания
---

**func generateAccountID() string {**
- объявление функции генерации ID счета
---

**return fmt.Sprintf("%d", time.Now().UnixNano())**
- генерация ID на основе текущего времени в наносекундах
---

# account/service.go ⚙️

---
- файл содержит реализацию банковских операций

**package account**

**import (**
<br>**"sort"**
<br>**"strings"**
<br>**"time"**
<br>**"bank-app/errors"**
<br>**"bank-app/types"**
<br>**"fmt"**
**)**

- импорт компонентов:
1. sort - сортировка данных
2. strings - работа со строками
3. time - работа со временем
4. bank-app/errors - кастомные ошибки
5. bank-app/types - пользовательские типы
6. fmt - форматирование строк
---

**type AccountService interface {**
<br>**Deposit(amount float64) error**
<br>**Withdraw(amount float64) error**
<br>**Transfer(to *Account, amount float64) error**
<br>**GetBalance() float64**
<br>**GetStatement() string**
**}**

- интерфейс AccountService с методами банковских операций:
1. Deposit - пополнение счета
2. Withdraw - снятие средств
3. Transfer - перевод между счетами
4. GetBalance - получение баланса
5. GetStatement - получение выписки
---

**func (a *Account) Deposit(amount float64) error {**
- объявление метода пополнения счета
---

**if amount <= 0 {**
<br>**return errors.ErrInvalidAmount**
<br>**}**
- проверка корректности суммы, возврат ошибки если сумма не положительная
---

**a.Balance += amount**
- увеличение баланса на указанную сумму
---

**a.Transactions = append(a.Transactions, types.Transaction{**
<br>**Type:      types.Deposit,**
<br>**Amount:    amount,**
<br>**Timestamp: time.Now(),**
<br>**})**
- добавление транзакции пополнения в историю
---

**return nil**
- возврат успешного выполнения
---

**func (a *Account) Withdraw(amount float64) error {**
- объявление метода снятия средств
---

**if amount <= 0 {**
<br>**return errors.ErrInvalidAmount**
<br>**}**
- проверка корректности суммы
---

**if a.Balance < amount {**
<br>**return errors.ErrInsufficientFunds**
<br>**}**
- проверка достаточности средств на счете
---

**a.Balance -= amount**
- уменьшение баланса на указанную сумму
---

**a.Transactions = append(a.Transactions, types.Transaction{**
<br>**Type:      types.Withdraw,**
<br>**Amount:    amount,**
<br>**Timestamp: time.Now(),**
<br>**})**
- добавление транзакции снятия в историю
---

**return nil**
- возврат успешного выполнения
---

**func (a *Account) Transfer(to *Account, amount float64) error {**
- объявление метода перевода средств
---

**if amount <= 0 {**
<br>**return errors.ErrInvalidAmount**
<br>**}**
- проверка корректности суммы
---

**if a.Balance < amount {**
<br>**return errors.ErrInsufficientFunds**
<br>**}**
- проверка достаточности средств
---

**if a.ID == to.ID {**
<br>**return errors.ErrSameAccountTransfer**
<br>**}**
- проверка что перевод не на тот же счет
---

**a.Balance -= amount**
<br>**to.Balance += amount**
- списание суммы с отправителя и зачисление получателю
---

**now := time.Now()**
<br>**a.Transactions = append(a.Transactions, types.Transaction{**
<br>**Type:      types.Transfer,**
<br>**Amount:    amount,**
<br>**Timestamp: now,**
<br>**TargetID:  to.ID,**
<br>**})**
<br>**to.Transactions = append(to.Transactions, types.Transaction{**
<br>**Type:      types.Transfer,**
<br>**Amount:    amount,**
<br>**Timestamp: now,**
<br>**TargetID:  a.ID,**
<br>**})**
- добавление транзакций перевода в историю обоих счетов
---

**return nil**
- возврат успешного выполнения
---

**func (a *Account) GetBalance() float64 {**
- объявление метода получения баланса
---

**return a.Balance**
- возврат текущего баланса счета
---

**func (a *Account) GetStatement() string {**
- объявление метода получения выписки
---

**sb := strings.Builder{}**
- создание построителя строк для эффективной конкатенации
---

**sb.WriteString(fmt.Sprintf("Выписка по счету %s\n", a.ID))**
<br>**sb.WriteString(fmt.Sprintf("Владелец: %s\n", a.OwnerName))**
<br>**sb.WriteString(fmt.Sprintf("Текущий баланс: %.2f\n\n", a.Balance))**
<br>**sb.WriteString("История транзакций:\n")**
- формирование заголовка выписки с информацией о счете
---

**sort.Slice(a.Transactions, func(i, j int) bool {**
<br>**return a.Transactions[i].Timestamp.Before(a.Transactions[j].Timestamp)**
<br>**})**
- сортировка транзакций по времени (от старых к новым)
---

**for _, t := range a.Transactions {**
<br>**switch t.Type {**
<br>**case types.Deposit:**
<br>**sb.WriteString(fmt.Sprintf("[%s] +%.2f (Пополнение)\n", t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount))**
<br>**case types.Withdraw:**
<br>**sb.WriteString(fmt.Sprintf("[%s] -%.2f (Снятие)\n", t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount))**
<br>**case types.Transfer:**
<br>**if t.TargetID == a.ID {**
<br>**sb.WriteString(fmt.Sprintf("[%s] +%.2f (Перевод от %s)\n", t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount, t.TargetID))**
<br>**} else {**
<br>**sb.WriteString(fmt.Sprintf("[%s] -%.2f (Перевод к %s)\n", t.Timestamp.Format("02.01.2006 15:04:05"), t.Amount, t.TargetID))**
<br>**}**
<br>**}**
<br>**}**
- формирование списка транзакций с форматированием в зависимости от типа операции
---

**return sb.String()**
- возврат готовой выписки в виде строки
---

# storage/memory_storage.go 💾

---
- файл содержит реализацию хранилища в памяти

**package storage**

**import (**
<br>**"bank-app/account"**
<br>**"bank-app/errors"**
**)**

- импорт компонентов:
1. bank-app/account - работа со счетами
2. bank-app/errors - кастомные ошибки
---

**type Storage interface {**
<br>**SaveAccount(account *account.Account) error**
<br>**LoadAccount(accountID string) (*account.Account, error)**
<br>**GetAllAccounts() ([]*account.Account, error)**
**}**

- интерфейс Storage для работы с хранилищем:
1. SaveAccount - сохранение счета
2. LoadAccount - загрузка счета по ID
3. GetAllAccounts - получение всех счетов
---

**type InMemoryStorage struct {**
<br>**accounts map[string]*account.Account**
**}**

- структура InMemoryStorage для хранения счетов в памяти:
1. accounts - карта для хранения счетов по их ID
---

**func NewInMemoryStorage() *InMemoryStorage {**
- объявление конструктора хранилища
---

**return &InMemoryStorage{**
<br>**accounts: make(map[string]*account.Account),**
<br>**}**
- создание нового экземпляра с инициализированной картой счетов
---

**func (s *InMemoryStorage) SaveAccount(account *account.Account) error {**
- объявление метода сохранения счета
---

**s.accounts[account.ID] = account**
- сохранение счета в карте по его ID
---

**return nil**
- возврат успешного выполнения
---

**func (s *InMemoryStorage) LoadAccount(accountID string) (*account.Account, error) {**
- объявление метода загрузки счета
---

**account, exists := s.accounts[accountID]**
<br>**if !exists {**
<br>**return nil, errors.ErrAccountNotFound**
<br>**}**
- поиск счета в карте, возврат ошибки если счет не найден
---

**return account, nil**
- возврат найденного счета
---

**func (s *InMemoryStorage) GetAllAccounts() ([]*account.Account, error) {**
- объявление метода получения всех счетов
---

**accounts := make([]*account.Account, 0, len(s.accounts))**
- создание слайса для хранения всех счетов
---

**for _, account := range s.accounts {**
<br>**accounts = append(accounts, account)**
<br>**}**
- итерация по всем счетам в карте и добавление их в слайс
---

**return accounts, nil**
- возврат слайса со всеми счетами
---

# go.mod 📦

---
- файл модуля Go с описанием зависимостей

**module bank-app**

**go 1.21**

- объявление модуля bank-app и версии Go 1.21
---

# Спасибо за внимание, аминь 🙏🏼
