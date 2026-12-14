/*
Программист Арсений любит разделять каждую крупную задачу на две помельче. Это очень удобно: сделал одну часть, отдохнул как следует и приступил к следующей. Но вот как потом объединить результаты?

Даны два слайса целых чисел nums1 и nums2. Напишите функцию Join(nums1, nums2 []int) []int, которая создаст новый слайс с ёмкостью в два слайса (ёмкость должна быть равна его длине). Скопируйте в него сначала значения nums1, затем nums2 и верните
*/
package main

import (
	"slices"
	"testing"
)

func Join(nums1, nums2 []int) []int {
	ln := len(nums1) + len(nums2)
	newNums := make([]int, ln)
	copy(newNums, nums1)
	copy(newNums[len(nums1):], nums2)
	return newNums
}

func TestJoin(t *testing.T) {
	type test struct {
		nums1    []int
		nums2    []int
		expected []int
	}

	tests := []test{
		{
			nums1:    []int{1, 2, 3},
			nums2:    []int{4, 5, 6, 7},
			expected: []int{1, 2, 3, 4, 5, 6, 7},
		},
		{
			nums1:    []int{},
			nums2:    []int{4, 5, 6, 7},
			expected: []int{4, 5, 6, 7},
		},
		{
			nums1:    []int{4, 5, 6, 7},
			nums2:    []int{},
			expected: []int{4, 5, 6, 7},
		},
		{
			nums1:    []int{},
			nums2:    []int{},
			expected: []int{},
		},
		{
			nums1:    []int{4, 6, 149, 5, 2, 1},
			nums2:    []int{99},
			expected: []int{4, 6, 149, 5, 2, 1, 99},
		},
	}

	for _, tc := range tests {
		res := Join(tc.nums1, tc.nums2)

		if cap(res) != cap(tc.nums1)+cap(tc.nums2) {
			t.Fatalf("expected cap: %v, got cap: %v",
				cap(tc.nums1)+cap(tc.nums2), cap(res))
		}

		if !slices.Equal(res, tc.expected) {
			t.Fatalf("expected: %v, got: %v", tc.expected, res)
		}

	}
}
