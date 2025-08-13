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

func (val Animal) DecreaseHealth(percentage int) HealthChanger {
	val.health = val.health - val.health*float64(percentage)/float64(100.0)
	if val.health <= val.getDeadLimit() {
		return NewMonkeyDead(val.health)
	}
	return MonkeyAliveSetHealth(val.health)
}
func (val *Animal) getDeadLimit() float64 {
	return 30.0
}

// Generate random number between min and max (10 and 25)
func feedIncreasePercentage() float64 {
	return rand.Float64()*(maxFeedIncrease-minFeedIncrease) + minFeedIncrease
}

func reduceHealth() int {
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
type MonkeyAlive struct {
	name   string
	animal Animal
}

func NewMonkeyAlive() *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.name = "Monkey Alive"
	monkey.animal = *NewAnimal()
	return monkey
}
func NewMonkeyAliveCopy(other *MonkeyAlive) *MonkeyAlive {
	return &MonkeyAlive{name: other.name, animal: other.animal}
}

func MonkeyAliveSetHealth(health float64) *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.name = "Monkey Alive"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}

func (val MonkeyAlive) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.animal.getDeadLimit() {
		return NewMonkeyDead(val.animal.health)
	}
	return MonkeyAliveSetHealth(val.animal.health)
}

func (val MonkeyAlive) Feed(percentage int) HealthChanger {
	val.animal.health = val.animal.health + val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health > 100.0 {
		val.animal.health = 100.0
	}
	return MonkeyAliveSetHealth(val.animal.health)
}

func (val MonkeyAlive) getHealth() float64 {
	return val.animal.health
}

func (val MonkeyAlive) getDeadLimit() float64 {
	return val.animal.getDeadLimit()
}

func (val MonkeyAlive) MoreFeed(addFeed increaseHealthType) HealthChanger {
	feed := addFeed()
	ret := val.Feed(int(feed))
	return ret
}
func (val MonkeyAlive) LessHealth() HealthChanger {
	reduction := reduceHealth()
	return val.DecreaseHealth(reduction)
}

type MonkeyDead struct {
	health float64
	name   string
	animal Animal
}

func NewMonkeyDead(health float64) *MonkeyDead {
	monkey := new(MonkeyDead)
	monkey.name = "Monkey Dead"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}
func NewMonkeyDeadCopy(other *MonkeyDead) *MonkeyDead {
	return &MonkeyDead{name: other.name, animal: other.animal}
}

func (val MonkeyDead) DecreaseHealth(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.name = "Monkey Dead"
	monkey.animal = val.animal
	return monkey
}
func (val MonkeyDead) Feed(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.health = val.health
	monkey.name = "Monkey Dead"
	monkey.animal = val.animal
	return monkey
}

func (val MonkeyDead) getHealth() float64 {
	return val.animal.health
}

func (val MonkeyDead) MoreFeed(addFeed increaseHealthType) HealthChanger {
	return NewMonkeyDeadCopy(&val)
}
func (val MonkeyDead) LessHealth() HealthChanger {
	return NewMonkeyDeadCopy(&val)
}
func (val MonkeyDead) getDeadLimit() float64 {
	return val.animal.getDeadLimit()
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
