/*Программист Арсений тратит много денег на разработку проекта своей мечты. Ему нужна программа, которая подсчитывает его расходы.

Реализуйте функции:
    topUpBalance(amount float64) error, которая увеличивает баланс на amount
    chargeFromBalance(amount float64) error, которая уменьшает баланс на amount
    TopUpAndGetBalance(amount float64) (float64, error) и ChargeFromAndGetBalance(amount float64) (float64, error), которые вызывают соответствующие функции и возвращают итоговый баланс

Баланс должен быть равен нулю (в начале работы программы) и храниться в глобальной переменной Balance.

Во всех функциях нужно возвращать итоговый баланс и/или ошибку в случае её возникновения:
    если ошибка в неправильном значении amount — ошибку amount is incorrect
    если некорректен итоговый баланс при выводе из функций TopUpAndGetBalance или ChargeFromAndGetBalance — ошибку balance is incorrect
*/

package main

import (
	"errors"
	"fmt"
	"math"
)

var (
	Balance      = 0.0
	errorAmount  = errors.New("amount is incorrect")
	errorBalance = errors.New("balance is incorrect")
)

func topUpBalance(amount float64) error {
	if amount <= 0 {
		return errorAmount
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errorAmount
	}
	Balance += amount
	return nil
}

func chargeFromBalance(amount float64) error {
	if amount <= 0 {
		return errorAmount
	}
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errorAmount
	}
	if Balance < amount {
		return errorAmount
	}
	Balance -= amount
	return nil
}

func TopUpAndGetBalance(amount float64) (float64, error) {
	err := topUpBalance(amount)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(Balance) || math.IsInf(Balance, 0) {
		return 0, errorBalance
	}
	if Balance < 0 {
		return 0, errorBalance
	}
	return Balance, nil
}

func ChargeFromAndGetBalance(amount float64) (float64, error) {
	err := chargeFromBalance(amount)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(Balance) || math.IsInf(Balance, 0) {
		return 0, errorBalance
	}
	if Balance < 0 {
		return 0, errorBalance
	}
	return Balance, nil
}

func testTask3() {
	fmt.Println(TopUpAndGetBalance(99999))
	fmt.Println(Balance)

	fmt.Println(topUpBalance(-100))
	fmt.Println(topUpBalance(0))
	fmt.Println(chargeFromBalance(0))
	fmt.Println(chargeFromBalance(-1000))
	fmt.Println(TopUpAndGetBalance(-100))
	fmt.Println(TopUpAndGetBalance(0))
	fmt.Println(ChargeFromAndGetBalance(0))
	fmt.Println(ChargeFromAndGetBalance(-1000))

	Balance -= 100000000
	fmt.Println(TopUpAndGetBalance(1))
}
