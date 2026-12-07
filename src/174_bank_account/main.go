package main

import (
	"errors"
	"fmt"
)

type Account struct{ balance float64 }

func (a *Account) Deposit(x float64) { a.balance += x }

func (a *Account) Withdraw(x float64) error {
	if x > a.balance {
		return errors.New("insufficient funds")
	}
	a.balance -= x
	return nil
}

func main() {
	acc := &Account{}
	acc.Deposit(100)
	fmt.Println(acc.Withdraw(30), acc.balance)
	fmt.Println(acc.Withdraw(500), acc.balance)
}
