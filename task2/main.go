package main

import (
	"fmt"

	"github.com/furagnaut-dev/ap1-assignment1/task2/account"
)

func borrow(a *account.Account, id int) {
	err := a.Borrow(id)
	switch err {
	case nil:
		fmt.Printf("%s borrowed book %d\n", a.Name, id)
	case account.Fined:
		fmt.Printf("cannot borrow %d: %s %v %v\n", id, a.Name, err, a.Fines)
	case account.LimitReached:
		fmt.Printf("cannot borrow %d: %s %v %d books\n", id, a.Name, err, account.MaxBooks)
	case account.AlreadyBorrowed:
		fmt.Printf("cannot borrow %d: book %d %v %s\n", id, id, err, a.Name)
	}
}

func returnBook(a *account.Account, id, daysLate int) {
	if err := a.Return(id, daysLate); err != nil {
		fmt.Printf("cannot return %d: book %d %v %s\n", id, id, err, a.Name)
		return
	}
	fmt.Printf("%s returned book %d, %d days late\n", a.Name, id, daysLate)
}

func pay(a *account.Account, amount account.Money) {
	change, err := a.Pay(amount)
	if err != nil {
		fmt.Printf("cannot pay %v: %v\n", amount, err)
		return
	}
	fmt.Printf("%s paid %v, change %v, fines left %v\n", a.Name, amount, change, a.Fines)
}

func main() {
	fmt.Println(account.Money(1250000), account.Money(-500), account.Money(0), account.Money(999))

	a := account.Account{Name: "aruzhan"}
	for _, id := range []int{101, 205, 101, 310, 412} {
		borrow(&a, id)
	}
	fmt.Println(a)

	returnBook(&a, 205, 4)
	returnBook(&a, 999, 0)
	fmt.Println(a)

	borrow(&a, 500)
	pay(&a, 300)
	pay(&a, 1000)
	borrow(&a, 500)
	fmt.Println(a)
}
