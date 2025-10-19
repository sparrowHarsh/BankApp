package bankiface

//--- Abstraction vis interface

type Account interface {
	Deposite(amount float64)
	Withdraw(amount float64)
	GetBalance() float64
	GetAccountType() string
}
