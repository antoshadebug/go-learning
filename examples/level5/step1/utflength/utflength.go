package utflength

import (
	"errors"
	"unicode/utf8"
)

var ErrInvalidUTF8 = errors.New("invalid utf8")

func GetUTFLength(input []byte) (int, error) {
	if !utf8.Valid(input) {
		return 0, ErrInvalidUTF8
	}

	return utf8.RuneCount(input), nil
}

/*
func print() {
	text := []byte("hellow")
	fmt.Println(text)
	fmt.Println(GetUTFLength(text))
}*/
