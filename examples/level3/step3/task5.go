/*Напиши функцию:
func OnlyEven(nums []int) []int
Условие: функция принимает слайс целых чисел и возвращает новый слайс, содержащий только чётные числа из исходного.
Требования:
1. Сохранять исходный порядок элементов.
2. Не изменять исходный слайс.
3. Если чётных чисел нет — вернуть пустой слай*/

package main

import "fmt"

func OnlyEven(nums []int) []int {
	newNums := []int{}
	for i := 0; i < len(nums); i++ {
		if nums[i]%2 == 0 {
			newNums = append(newNums, nums[i])
		}
	}
	return newNums
}

func OnlyOdd(nums []int) []int {
	newNums := []int{}
	for i := 0; i < len(nums); i++ {
		if nums[i]%2 == 1 || nums[i]%2 == -1 {
			newNums = append(newNums, nums[i])
		}
	}
	return newNums
}

func main() {
	nums := []int{1, 4, 7, 8, 10, 13, 15, 22}
	numsMinus := []int{-5, -2, -1, 0, 3, 4}
	fmt.Println(OnlyEven(nums))
	fmt.Println(OnlyOdd(numsMinus))
}
