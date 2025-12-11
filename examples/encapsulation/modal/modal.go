package modal

import (
	"fmt"
)

type account struct {
	name     string
	password string
	balance  float64
}

func (a *account) SetFields(field string, value any) {
	switch field {
	case "name":
		if v, ok := value.(string); ok {
			a.name = v
		}
	case "password":
		if v, ok := value.(string); ok {
			a.password = v
		}
	case "balance":
		if v, ok := value.(float64); ok {
			a.balance = v
		}
	}
}

func NewAccount(name string, password string, balance float64) *account {
	return &account{
		name:     name,
		password: password,
		balance:  balance,
	}
}

// String implements fmt.Stringer interface to display Account fields
func (a account) String() string {
	return fmt.Sprintf("Account{name: %s, password: %s, balance: %.2f}", a.name, a.password, a.balance)
}

// Getter methods for encapsulated fields
func (a account) GetName() string {
	return a.name
}

func (a account) GetPassword() string {
	return a.password
}

func (a account) GetBalance() float64 {
	return a.balance
}
