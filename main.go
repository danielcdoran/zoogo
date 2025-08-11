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

type HealthChanger interface {
	DecreaseHealth(int) HealthChanger
	Feed(int) HealthChanger
	getHealth() float64
}
type MonkeyAlive struct {
	health float64
	name   string
}

func NewMonkeyAlive() *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.health = 100.0
	monkey.name = "Monkey Alive"
	return monkey
}

func MonkeyAliveSetHealth(health float64) *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.health = health
	monkey.name = "Monkey Alive"
	return monkey
}
func (val MonkeyAlive) Equal(other MonkeyAlive) bool {
	return nearlyEqual(val.health, other.health, 0.001)
}

func (val MonkeyAlive) DecreaseHealth(percentage int) HealthChanger {
	val.health = val.health - val.health*float64(percentage)/float64(100.0)
	if val.health <= val.getDeadLimit() {
		return NewMonkeyDead(val.health)
	}
	return MonkeyAliveSetHealth(val.health)
}

func (val MonkeyAlive) Feed(percentage int) HealthChanger {
	val.health = val.health + val.health*float64(percentage)/float64(100.0)
	if val.health > 100.0 {
		val.health = 100.0
	}
	return MonkeyAliveSetHealth(val.health)
}

func (val MonkeyAlive) getHealth() float64 {
	return val.health
}

func (val *MonkeyAlive) getDeadLimit() float64 {
	return 30.0
}

type MonkeyDead struct {
	health float64
	name   string
}

func NewMonkeyDead(health float64) *MonkeyDead {
	monkey := new(MonkeyDead)
	monkey.health = health
	monkey.name = "Monkey Dead"
	return monkey
}

func (val MonkeyDead) DecreaseHealth(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.health = val.health
	monkey.name = "Monkey Dead"
	return monkey
}
func (val MonkeyDead) Feed(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.health = val.health
	monkey.name = "Monkey Dead"
	return monkey
}

func (val MonkeyDead) getHealth() float64 {
	return val.health
}

func (val MonkeyDead) Equal(other MonkeyDead) bool {
	return nearlyEqual(val.health, other.health, 0.001)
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
