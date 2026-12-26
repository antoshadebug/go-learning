/*Функция Multiply(a, b int) int (пакет main) возвращает произведение двух переданных чисел. Напишите тест TestMultiply(t *testing.T) для проверки корректности работы.*/

package multiply

import "testing"

func TestMultiply(t *testing.T) {
	numbers := []int{3, 3, 7, 10, 132, 0, 4, -3, -4, -4}
	expected := []int{9, 70, 0, -12, 16}
	for i := 0; i < len(expected); i++ {
		got := Multiply(numbers[i*2], numbers[i*2+1])
		if got != expected[i] {
			t.Fatalf("Тест №%d.\nОжидалось значение: %d\nФактическое значение: %d", i+1, expected[i], got)
		}
	}
}
