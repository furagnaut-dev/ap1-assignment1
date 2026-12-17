package loan

const MaxDays, GraceDays, LowRateUntil = 30, 3, 10
const RateLow, RateHigh, MaxFee = 100, 200, 3000

func ValidatePeriod(days int) (bool, string) {
	if days <= 0 {
		return false, "a loan must last at least 1 day"
	} else if days > MaxDays {
		return false, "the maximum is 30 days"
	}

	return true, "on time"
}

func LateFee(daysLate int) int {
	chargeable := daysLate - GraceDays
	if chargeable <= 0 {
		return 0
	}
	var counter int
	for day := GraceDays + 1; day <= daysLate; day++ {
		if day <= LowRateUntil {
			counter += RateLow
		} else {
			counter += RateHigh
		}
	}
	if counter > MaxFee {
		counter = MaxFee
	}
	return counter
}
