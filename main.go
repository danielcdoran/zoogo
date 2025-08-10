package main

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
)

// Define states
type Health float64

type HealthStatus int

const maxFeedIncrease = 25.0
const minFeedIncrease = 10.0

const (
	Alive HealthStatus = iota
	Dead
)

const InitialHealth = 100.0
const InitialHealthStatus = Alive

type Animal struct {
	health       Health
	healthStatus HealthStatus
}

func NewAnimal() *Animal {
	animal := new(Animal)
	animal.health = 100.0
	animal.healthStatus = Alive
	return animal
}

func NewAnimalSet(initial Health) *Animal {
	animal := new(Animal)
	animal.health = initial
	animal.healthStatus = Alive
	return animal
}

type increaseHealth func() float64

type Monkey struct {
	name   string
	animal Animal
	state  HealthChanger

	// fn     func(*int)
}

//	from https://stackoverflow.com/questions/47969385/go-float-comparison
//
// ABS does not have float32 value

func NewMonkey() *Monkey {
	monkey := new(Monkey)
	monkey.name = "Monkey"
	// monkey.animal = Animal{health: 100.0 ,healthStatus: Alive}
	monkey.state = MonkeyAlive{health: 100}
	return monkey
}

func NewMonkeySet(initial Health) *Monkey {
	monkey := new(Monkey)
	// monkey.animal = Animal{health: 100.0 ,healthStatus: Alive}
	monkey.animal = *NewAnimalSet(initial)
	return monkey
}
func (monkey *Monkey) DecreaseHealth(percentage int) {
	if monkey.animal.healthStatus == Alive {
		val := float64(monkey.animal.health) * float64(percentage) / float64(100.0)
		val2 := float64(monkey.animal.health) - val
		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
		monkey.animal.health = Health(val2)
		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
	} else {
		fmt.Println("Animal is already dead")
		return
	}
	// Might have died in the transition
	if monkey.animal.health <= monkey.getDeadLimit() {
		monkey.animal.healthStatus = Dead
		fmt.Println("Animal has died")
	}
}

func (monkey *Monkey) Feed(percentage float64) {
	if monkey.animal.healthStatus == Alive {
		val := float64(monkey.animal.health) * float64(percentage) / float64(100.0)
		monkey.animal.health = Health(float64(monkey.animal.health) + val)
		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
		if monkey.animal.health > 100.0 {
			monkey.animal.health = 100.0
		}
		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
	} else {
		fmt.Println("Animal is already dead")
		return
	}
	// Might have died in the transition
	if monkey.animal.health <= monkey.getDeadLimit() {
		monkey.animal.healthStatus = Dead
		fmt.Println("Animal has died")
	}
}

func (monkey *Monkey) getDeadLimit() Health {
	return Health(30.0)
}

func reduceHealth() int {
	const max = 20
	const min = 0
	return rand.Intn(max-min) - min
}

// Generate random number between min and max (10 and 25)
func feedIncreasePercentage() float64 {
	// rand.Seed(time.Now().UTC().UnixNano())
	return rand.Float64()*(maxFeedIncrease-minFeedIncrease) + minFeedIncrease
}

type increaseHealthType func() float64

// I thought this needed a parameter to hve a different random value each time but it doesnt
func singleFeedValue() increaseHealthType {
	allowChanges := true
	a := feedIncreasePercentage()

	return func() float64 {
		if allowChanges {
			allowChanges = false
		}
		return a
	}
}

func nearlyEqual(a, b, epsilon float64) bool {

	// already equal?
	if a == b {
		return true
	}

	diff := math.Abs(a - b)
	if a == 0.0 || b == 0.0 || diff < math.SmallestNonzeroFloat64 {
		return diff < epsilon*math.SmallestNonzeroFloat64
	}

	return diff/(math.Abs(a)+math.Abs(b)) < epsilon
}

type Monkeyer interface {
	DecreaseHealth()
}

type Thing struct {
	state Monkeyer
}

// type MonkeyAlive struct {
// 	health Health
// 	Monkeyer
// }

// func (s *MonkeyAlive) DecreaseHealth() {
// 	s.health = s.health + 10
// }

type MonkeyDeaded struct {
	health Health
}

func (s *MonkeyDeaded) DecreaseHealth() {
	s.health = s.health - 10
}

type HealthChanger interface {
	DecreaseHealth(int) HealthChanger
}
type MonkeyAlive struct {
	health float64
}

func NewMonkeyAlive() *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.health = 100.0
	return monkey
}

func MonkeyAliveSetHealth(health float64) *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.health = health
	return monkey
}
func (val MonkeyAlive) DecreaseHealth(percentage int) HealthChanger {
	val.health = val.health - val.health*float64(percentage)/float64(100.0)
	if val.health <= val.getDeadLimit() {
		return MonkeyDead{val.health}
	}
	return MonkeyAliveSetHealth(val.health)
}

func (val *MonkeyAlive) getDeadLimit() float64 {
	return 30.0
}

type MonkeyDead struct {
	health float64
}

func NewMonkeyDead(health float64) *MonkeyDead {
	monkey := new(MonkeyDead)
	monkey.health = health
	return monkey
}

func (val MonkeyDead) DecreaseHealth(percentage int) HealthChanger {

	return MonkeyDead{val.health}
}

// func (val MonkeyAlive) DecreaseHealth(percentage int) HealthChanger {
// 	val.health = val.health - val.health*float64(percentage)/float64(100.0)
// 	// Might have died in the transition
// 	if val.health <= val.getDeadLimit() {
// 		return MonkeyDead{health: val.health}
// 	}
// 	return MonkeyAlive{val.health}
// }

// func (monkey *Monkey) DecreaseHealth(percentage int) {
// 	if monkey.animal.healthStatus == Alive {
// 		val := float64(monkey.animal.health) * float64(percentage) / float64(100.0)
// 		val2 := float64(monkey.animal.health) - val
// 		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
// 		monkey.animal.health = Health(val2)
// 		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
// 	} else {
// 		fmt.Println("Animal is already dead")
// 		return
// 	}
// 	// Might have died in the transition
// 	if monkey.animal.health <= monkey.getDeadLimit() {
// 		monkey.animal.healthStatus = Dead
// 		fmt.Println("Animal has died")
// 	}
// }

func main() {
	animal := NewAnimal()
	fmt.Println(animal)
	monkey := NewMonkey()
	fmt.Println(monkey)

	var m1 HealthChanger
	m1 = MonkeyAliveSetHealth(32.0)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(reflect.TypeOf(m1))
}
