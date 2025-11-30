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

---

# Спасибо за внимание, аминь 🙏🏼
