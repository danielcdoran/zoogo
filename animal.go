package main

type Animal struct {
	health float64
}

func NewAnimal() *Animal {
	animal := new(Animal)
	animal.health = 100.0
	return animal
}
func NewAnimalCopy(other *Animal) *Animal {
	return &Animal{health: other.health}
}

func NewAnimalSet(initial float64) *Animal {
	animal := new(Animal)
	animal.health = initial
	return animal
}
