/*Да, если результаты двух задач идут друг за другом, соединять их легко. Но бывают ситуации и посложнее…

Дан слайс nums из 2n элементов в формате [x0,x1,...,xn,y0,y1,...,yn]. Создайте функцию Mix(nums []int) []int, которая вернёт слайс со значениями в таком порядке: [x0,y0,x1,y1,...,xn,yn].*/

package main

import "fmt"

func Mix(nums []int) []int {
	newNums := make([]int, len(nums))
	oneNums := nums[:len(nums)/2]
	twoNums := nums[len(nums)/2:]
	for i := 0; i < len(nums)/2; i++ {
		newNums[i*2] = oneNums[i]
		newNums[i*2+1] = twoNums[i]
	}
	return newNums
}

func main() {
	nums := []int{1, 3, 5, 2, 4, 6}
	fmt.Println(Mix(nums))
	//Mix(nums)
}
