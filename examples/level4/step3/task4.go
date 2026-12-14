package main

import "errors"

type Car struct {
	Brand string
	Model string
	Year  int
	Color string
}

func NewCar(brand, model string, year int, color string) *Car {
	return &Car{
		Brand: brand,
		Model: model,
		Year:  year,
		Color: color,
	}
}

type Owner struct {
	Name       string
	Age        int
	HasLicense bool
}

func NewOwner(name string, age int) (*Owner, error) {
	if name == "" {
		return nil, errors.New("name is empty")
	}
	if age == 0 {
		age = 18
	}
	return &Owner{Name: name, Age: age, HasLicense: true}, nil
}
