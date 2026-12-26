/*
Функция Sum(a, b int) int (пакет main) возвращает результат суммирования чисел a и b. Напишите тест TestSum(t *testing.T) для проверки корректности работы.
Примечания

Функцию Sum(a, b int) int реализовывать не нужно.
*/

package sum

import "testing"

func TestSum(t *testing.T) {
	numbers := []int{2, 3, 0, 0, -2, 5, -3, -4}
	expected := []int{5, 0, 3, -7}
	for i := 0; i < len(expected); i++ {
		got := Sum(numbers[i*2], numbers[i*2+1])
		if got != expected[i] {
			t.Fatalf("Сумма = %d, а ожидалось = %d. Тест №%d", got, expected[i], i+1)
		}
	}
}
