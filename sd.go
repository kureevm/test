package main

import "errors"

var (
	Balance = 0.0
	er1     = errors.New("amount is incorrect")
	er2     = errors.New("balance is incorrect")
)

func topUpBalance(amount float64) error {
	if amount > 0 {
		Balance += amount
	} else {
		return er1
	}
	return nil
}
func chargeFromBalance(amount float64) error {
	if amount > 0 {
		Balance -= amount
	} else {
		return er1
	}
	return nil
}
func TopUpAndGetBalance(amount float64) (float64, error) {
	if topUpBalance(amount) == nil && Balance >= 0 {
		return Balance, nil
	}
	if topUpBalance(amount) == nil && Balance < 0 {
		return 0, er2
	}
	return 0, er1
}
func ChargeFromAndGetBalance(amount float64) (float64, error) {
	if chargeFromBalance(amount) == nil && Balance >= 0 {
		return Balance, nil
	}
	if chargeFromBalance(amount) == nil && Balance < 0 {
		return 0, er2
	}
	return 0, er1
}
