package main

import (
	"fmt"

	"github.com/sparrowHarsh/BankApp/bankiface"
)

// -- Encapsulation with struct (class)

type BaseAccount struct {
	accountNumber string
	balance       float64
}

/**
* BaseAccount: It is like a base class
* (b *BaseAccount) is like overriding methods in a subclass
* SO we can say that it is inheritance w.r.t other languages
* But GO uses composition and interfaces, not inheritance
* Any type that has Deposite methods automatically implements the interface, we dont need to
* mention the interface in the struct or method definations
 */

func (b *BaseAccount) Deposite(amount float64) {
	if amount <= 0 {
		fmt.Println("Invalid deposit amount.")
		return
	}
	b.balance += amount
	fmt.Printf("Deposited %.2f successfully.\n", amount)
}

// Withdraw deducts money if enough balance
func (b *BaseAccount) Withdraw(amount float64) {
	if amount > b.balance {
		fmt.Println("Insufficient funds.")
		return
	}
	b.balance -= amount
	fmt.Printf("Withdrawn %.2f successfully.\n", amount)
}

// GetBalance returns account balance
func (b *BaseAccount) GetBalance() float64 {
	return b.balance
}

// ----------- Inheritance (Embedding) ------

// saving accounts "Inherits" BaseAccount using embedding
type SavingsAccount struct {
	BaseAccount
	interestRate float64
}

func (s *SavingsAccount) GetAccountType() string {
	return "Savings Account"
}

// CurrentAccount also embeds BaseAccount
type CurrentAccount struct {
	BaseAccount
	overdraftLimit float64
}

func (c *CurrentAccount) GetAccountType() string {
	return "Current Account"
}

// ------------------ Polymorphism ------------------

// DisplayAccountDetails accepts any Account type (interface)
func DisplayAccountDetails(a bankiface.Account) {
	fmt.Println("-------------------------------")
	fmt.Println("Account Type:", a.GetAccountType())
	fmt.Printf("Balance: %.2f\n", a.GetBalance())
	fmt.Println("-------------------------------")
}

func main() {
	// Create a Savings Account
	savings := &SavingsAccount{
		BaseAccount:  BaseAccount{accountNumber: "SA123", balance: 1000},
		interestRate: 4.5,
	}

	// Create a Current Account
	current := &CurrentAccount{
		BaseAccount:    BaseAccount{accountNumber: "CA456", balance: 2000},
		overdraftLimit: 500,
	}

	// Perform operations (Encapsulation)
	savings.Deposite(500)
	savings.Withdraw(200)
	current.Withdraw(1000)
	current.Deposite(1500)

	// Polymorphism in action
	var accountList []bankiface.Account = []bankiface.Account{savings, current}

	for _, acc := range accountList {
		DisplayAccountDetails(acc)
	}
}
