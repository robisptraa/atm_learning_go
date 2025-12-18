package service

import (
	"errors"
	"atm-console-go/internal/model"
	"atm-console-go/internal/storage"
)

func Login(pin string) (*model.Account, error) {
	acc, ok := storage.Accounts[pin]
	if !ok {
		return nil, errors.New("PIN salah")
	}
	return acc, nil
}

func TarikTunai(acc *model.Account, amount int) error {
	if amount > acc.Saldo {
		return errors.New("Saldo tidak cukup")
	}
	acc.Saldo -= amount
	return nil
}

func SetorTunai(acc *model.Account, amount int) {
	acc.Saldo += amount
}
