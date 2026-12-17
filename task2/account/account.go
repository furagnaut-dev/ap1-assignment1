package account

import (
	"errors"
	"fmt"
	"strconv"
)

type Money int

var Fined = errors.New("has unpaid fines of")
var LimitReached = errors.New("has reached the limit of")
var AlreadyBorrowed = errors.New("is already borrowed by")
var NotBorrowed = errors.New("is not borrowed by")
var InvalidAmount = errors.New("payment must be positive")

func (m Money) String() string {
	var res string
	if m < 0 {
		res += "-"
		m = -m
	}
	s := strconv.Itoa(int(m))
	for i := len(s)-3; i > 0; i -= 3{
		s = s[:i] + " " + s[i:]
	}
	res += s
	return res + " KZT"
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name string
	Borrowed []int
	Fines Money
}
// Borrow needs a pointer to be linked to Account struct so that we can use the method when we have the instance of the account anywhere to chain Methods
func (a *Account) Borrow(id int) error {
	if a.Fines > 0 {
		return Fined
	} else if len(a.Borrowed) >= MaxBooks {
		return LimitReached
	}
	for _, b := range a.Borrowed {
		if b == id {
			return AlreadyBorrowed
		}
	}
	a.Borrowed = append(a.Borrowed, id)
	return nil
}

func (a *Account) Return(id, daysLate int) error {
	for i, b := range a.Borrowed {
		if b == id {
			a.Borrowed = append(a.Borrowed[:i], a.Borrowed[i+1:]...)
			if daysLate > 0 {
				a.Fines += Money(daysLate) * FinePerDay
			}
			return nil
		}
	}
	return NotBorrowed
}

func (a *Account) Pay(amount Money) (change Money, err error) {
	if amount <= 0 {
		return 0, InvalidAmount
	}
	if amount > a.Fines {
		change = amount - a.Fines
		a.Fines = 0
		return change, nil
	}
	a.Fines -= amount
	return 0, nil
}

func (a Account) String() string {
	return fmt.Sprintf("%s: %d books %v, fines %v", a.Name, len(a.Borrowed), a.Borrowed, a.Fines)
}