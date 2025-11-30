package storage

import (
    "bank-app/account"
    "bank-app/errors"
)

type Storage interface {
    SaveAccount(account *account.Account) error
    LoadAccount(accountID string) (*account.Account, error)
    GetAllAccounts() ([]*account.Account, error)
}

type InMemoryStorage struct {
    accounts map[string]*account.Account
}

func NewInMemoryStorage() *InMemoryStorage {
    return &InMemoryStorage{
        accounts: make(map[string]*account.Account),
    }
}

func (s *InMemoryStorage) SaveAccount(account *account.Account) error {
    s.accounts[account.ID] = account
    return nil
}

func (s *InMemoryStorage) LoadAccount(accountID string) (*account.Account, error) {
    account, exists := s.accounts[accountID]
    if !exists {
        return nil, errors.ErrAccountNotFound
    }
    return account, nil
}

func (s *InMemoryStorage) GetAllAccounts() ([]*account.Account, error) {
    accounts := make([]*account.Account, 0, len(s.accounts))
    for _, account := range s.accounts {
        accounts = append(accounts, account)
    }
    return accounts, nil
}