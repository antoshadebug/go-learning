/*Напишите тест для функции DeleteVowels(s string) string, которая должна удалять все гласные из строки английского языка (y гласной не считается).
Примечания

Используйте table driven testing. Функцию DeleteVowels реализовывать не нужно.*/

package deletevowels

import "testing"

type Test struct {
	input    string
	expected string
}

func TestDeleteVowels(t *testing.T) {
	tests := []Test{
		{"hello", "hll"},
		{"world", "wrld"},
		{"sky", "sky"},
		{"AEIOU", ""},
		{"", ""},
	}
	for i, test := range tests {
		got := DeleteVowels(test.input)
		if got != test.expected {
			t.Fatalf("\nTest №%d\nGot = %s\nExpected = %s", i+1, got, test.expected)
		}
	}
}
