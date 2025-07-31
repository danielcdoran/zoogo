package main

type Animal struct {
	health float32
}

// func NewAnimal() *Animal {
// 	p := new(Animal)
// 	p.health = 100.0
// 	return p
// }

func (b Animal) getHealth() float32 {
	return b.health
}

type Monkey struct {
	animal Animal
}

// func NewMonkey() *Monkey {
// 	p := new(Monkey)
// 	p.animal = Animal{}
// 	return p
// }

func main() {

}
