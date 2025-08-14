package main

import (
	"fmt"
	"math"
	"math/rand"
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

// func (val Animal) DecreaseHealth(percentage int) HealthChanger {
// 	val.health = val.health - val.health*float64(percentage)/float64(100.0)
// 	if val.health <= val.getDeadLimit() {
// 		return NewMonkeyDead(val.health)
// 	}
// 	return MonkeyAliveSetHealth(val.health)
// }

// func (val *Animal) getDeadLimit() float64 {
// 	return 30.0
// }

// Generate random number between min and max (10 and 25)
func feedIncreasePercentage() float64 {
	return rand.Float64()*(maxFeedIncrease-minFeedIncrease) + minFeedIncrease
}

//	func reduceHealth() int {
//		const max = 20
//		const min = 0
//		return rand.Intn(max-min) - min
//	}
func ReduceHealth() int {
	const max = 20
	const min = 0
	return rand.Intn(max-min) - min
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

type HealthChanger interface {
	DecreaseHealth(int) HealthChanger
	Feed(int) HealthChanger
	getHealth() float64
	MoreFeed(increaseHealthType) HealthChanger
	LessHealth() HealthChanger
}

func main() {

	var m1 HealthChanger
	m1 = NewMonkeyAlive()
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.Feed(20.0)
	fmt.Println(m1)
	m1 = m1.Feed(20.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
	m1 = m1.DecreaseHealth(29.0)
	fmt.Println(m1)
}
