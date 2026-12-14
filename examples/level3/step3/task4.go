/*Программист Арсений часто покупает одежду в торговых центрах, но терпеть не может искать на ней ценники и считать, хватит ему денег на новое худи или нет. А в дорогой одежде по заоблачным ценам вообще не видит смысла, ведь главное практичность!
Напишите программу, которая на основе неотсортированного слайса целых чисел (цен на одежду) выводит первые n (либо меньше, если остальные не подходят) элементов, которые меньше limit (суммы, которую Арсений выделил на шоппинг). Для этого напишите функцию UnderLimit(nums []int, limit int, n int) ([]int, error), которая будет возвращать первые n (либо меньше, если остальные не подходят) элементов, которые меньше limit. В случае ошибки функция должна вернуть nil и описание ошибки.*/

package main

import (
	"errors"
)

func UnderLimit(nums []int, limit int, n int) ([]int, error) {
	sortPrice := []int{}
	countLim := 0
	err := errors.New("Описание ошибки")
	if nums == nil {
		return nil, err
	}
	if n == 0 {
		return sortPrice, nil
	} else if n < 0 {
		return nil, err
	}
	for i := 0; i < len(nums); i++ {
		if nums[i] < limit {
			sortPrice = append(sortPrice, nums[i])
			countLim++
			if countLim == n {
				break
			}
		}
	}
	return sortPrice, nil
}
