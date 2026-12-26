package printer

import "testing"

/*func TestPrintHello(t *testing.T) {
	got := PrintHello("Igor")
	expected := "Hello, Igor!"

	if got != expected {
		t.Fatalf(`PrintHello("Igor") = %q, want %q`, got, expected)
	}
}*/

/*func TestPrintHello(t *testing.T) {
	t.Fail()
}*/

//Теперь давайте изменим тест так, чтобы он проверял, что в map есть имя Igor:

/*func TestPrintHello(t *testing.T) {
    got := PrintHello("Igor")
    expected := "Hello, Igor!"

    if got != expected {
        t.Fatalf(`PrintHello("Igor") = %q, want %q`, got, expected)
    }

    for name := range names {
        if name != "Igor" {
            t.Fatalf(`got %q, want %q`, name, "Igor")
        } else {
            break
        }
    }
}*/

// А что будет, если мы добавим ещё одно имя в map names?

func TestPrintHello(t *testing.T) {
	names["Petr"] = "Petr"
	got := PrintHello("Igor")
	expected := "Hello, Igor!"

	if got != expected {
		t.Fatalf(`PrintHello("Igor") = %q, want %q`, got, expected)
	}

	for name := range names {
		if name != "Igor" {
			t.Fatalf(`got %q, want %q`, name, "Igor")
		} else {
			break
		}
	}
}

// Почему тест падает, и как это исправить?
// PrintHello добавляет имя в мапу names. Встроенный оператор range возвращает элементы в случайном порядке. При каждом запуске теста порядок элементов в мапе names будет разным, поэтому тест упадёт.

func TestPrintHelloIvan(t *testing.T) {
	got := PrintHello("Ivan")
	expected := "Hello, Ivan!"

	if got != expected {
		t.Fatalf(`PrintHello("Ivan") = %q, want %q`, got, expected)
	}
}
