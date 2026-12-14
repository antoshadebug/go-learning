/* Девиз программиста Арсения: «Один слайс — хорошо, а два — лучше!» Воспользуемся им, чтобы решить задачу.

Дан слайс целых чисел nums. Ёмкость этого слайса больше его длины. Создайте функцию SliceCopy(nums []int) []int, которая вернёт новый слайс с длиной и ёмкостью, равной длине nums. Скопируйте в него значения из исходного слайса. */

package main

import "testing"

func SliceCopy(nums []int) []int {
	ln := len(nums)
	newNums := make([]int, ln)
	copy(newNums, nums)
	return newNums
}

func TestSliceCopy(t *testing.T) {
	type test struct {
		numsData []int
		numsCap  int
		expected []int
	}

	tests := []test{
		{
			numsData: []int{1, 2, 3},
			numsCap:  10,
			expected: []int{1, 2, 3},
		},
		{
			numsData: []int{},
			numsCap:  10,
			expected: []int{},
		},
	}
	for _, tc := range tests {
		originNums := make([]int, len(tc.numsData), tc.numsCap)

		res := SliceCopy(originNums)

		if len(res) != len(originNums) {
			t.Fatalf("expected len: %v, got len: %v", len(tc.expected), len(res))
		}

		if cap(res) != len(originNums) {
			t.Fatalf("expected cap: %v, got cap: %v", len(tc.expected), cap(res))
		}

	}
}
