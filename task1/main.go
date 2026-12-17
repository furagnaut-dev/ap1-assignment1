package main

import (
	"fmt"
	"io"

	"github.com/furagnaut-dev/ap1-assignment1/task1/loan"
)

func main() {
	var counter int = 1
	var valid, invalid, totalFees, maxFee int
	defer func() {
		summary(counter-1, valid, invalid, totalFees, maxFee)
	}()
	for {
		var period, daysKept int
		_, err := fmt.Scan(&period, &daysKept)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("input error: %v\n", err)
			break
		}

		fee := loan.LateFee(daysKept - period)
		ok, text := loan.ValidatePeriod(period)
		if ok {
			fmt.Printf("#%d period=%d kept=%d: %s, fee %d KZT\n", counter, period, daysKept, text, fee)
			valid++
			totalFees += fee
			if fee > maxFee {
				maxFee = fee
			}
			counter++
		} else {
			fmt.Printf("#%d invalid (%s)\n", counter, text)
			invalid++
			counter++
		}
	}
}

func summary(loans, valid, invalid, totalFees, maxFee int) {
	fmt.Printf("Summary: %d loans, %d valid, %d invalid, total fees %d KZT, max fee %d KZT\n", loans, valid, invalid, totalFees, maxFee)
}



