/*Функция GetUTFLength(input []byte) (int, error) возвращает длину строки UTF8 и ошибку ErrInvalidUTF8 (в случае возникновения). Напишите тест, который бы проверял возвращаемые функцией значения.*/

package utflength

import "testing"

type Test struct {
	input    string
	expected int
}

func TestGetUTFLength(t *testing.T) {
	tests := []Test{
		{"hello", 5},
		{"world", 5},
		{"sky", 3},
		{"AEIOUdt", 7},
		{"", 0},
	}
	for i, test := range tests {
		word := []byte(test.input)
		got, err := GetUTFLength(word)
		if err != nil {
			t.Fatalf("Неожиданная ошибка: %v", err)
		}
		if got != test.expected {
			t.Fatalf("№%d\nОжидалось: %d\nФакт: %d", i+1, test.expected, got)
		}
	}
}

func TestGetUTFLengthInvalidUTF8(t *testing.T) {
	input := []byte{0xff, 0xfe}

	_, err := GetUTFLength(input)

	if err != ErrInvalidUTF8 {
		t.Fatalf("Ожидалась ошибка ErrInvalidUTF8, получено: %v", err)
	}
}
