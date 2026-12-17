package account

type Money int

func (m Money) String() string {
	
}

const MaxBooks = 3
const FinePerDay Money = 100

type Account struct {
	Name string
	Borrowed []int
	Fines Money
}

func (a *Account) Borrow(id int) error {}

func (a *Account) Return(id, daysLate int) error {}

func (a *Account) Pay(amount Money) (change Money, err error) {}

func (a *Account) String() string