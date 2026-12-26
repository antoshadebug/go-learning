/*Дополните тест для функции Length из урока, чтобы покрытие кода составляло 100%.

func Length(a int) string {
    switch {
    case a < 0:
        return "negative"
    case a == 0:
        return "zero"
    case a < 10:
        return "short"
    case a < 100:
        return "long"
    }
    return "very long"
}

Примечания

Функцию Length реализовывать не нужно. Если решение не проходит, убедитесь, что покрытие кода — ровно 100%.*/

package length

import "testing"

type Test struct {
	in  int
	out string
}

var tests = []Test{
	{-1, "negative"},
	{0, "zero"},
	{5, "short"},
	{20, "long"},
	{110, "very long"},
}

func TestLength(t *testing.T) {
	for i, test := range tests {
		size := Length(test.in)
		if size != test.out {
			t.Errorf("#%d: Size(%d)=%s; want %s", i, test.in, size, test.out)
		}
	}
}
