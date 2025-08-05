package main

import (
	"fmt"
	"math/rand"
)

// Define states
type Health float32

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
type increaseHealth func() float32

type Monkey struct {
	animal Animal
	// addHealth increaseHealth
}

func (monkey *Monkey) DecreaseHealth(percentage int) {
	if monkey.animal.healthStatus == Alive {
		val := float32(monkey.animal.health) * float32(percentage) / float32(100.0)
		val2 := float32(monkey.animal.health) - val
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

// func (monkey *Monkey) IncreaseHealth(percentage int) {
// 	if monkey.animal.healthStatus == Alive {
// 		val := float32(monkey.animal.health) * float32(percentage) / float32(100.0)
// 		val2 := float32(monkey.animal.health) - val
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
// if monkey.animal.health <= 0.0 {
// 	monkey.animal.healthStatus = Dead
// 	fmt.Println("Animal has died")
// }

func (monkey *Monkey) getDeadLimit() Health {
	return Health(30.0)
}

func reduceHealth() int {
	const max = 20
	const min = 0
	return rand.Intn(max-min) - min
}

// Generate random number between min and max (10 and 25)
func feedIncreasePercentage() float32 {
	// rand.Seed(time.Now().UTC().UnixNano())
	return rand.Float32()*(maxFeedIncrease-minFeedIncrease) + minFeedIncrease
}

// func (monkey *Monkey) increaseHealth(increaseHealth moreHealth) {
// 	increasePercent := monkey.animal.health * increaseHealth
// 	monkey.animal.health += increasePercent
// }

type increaseHealthType func() float32

// Has a parameter (not used) so that each call is  a different type and so generates a different random number
func singleFeedValue(i int) func() float32 {
	allowChanges := true
	a := feedIncreasePercentage()

	return func() float32 {
		if allowChanges {
			// a = a + 15.0 this was just to make sure I  could see a change
			// allowChanges = a < 25.0
			allowChanges = false
		}
		fmt.Println("in func status %t %.2f", allowChanges, a)
		return a
	}
}

func health2(f increaseHealthType) float32 {
	fmt.Println("This health - ", f())
	return f()
}

func main() {
	monkeyIncrease := singleFeedValue(1)

	// monkey := Monkey{animal: Animal{health: InitialHealth, healthStatus: InitialHealthStatus}}
	// monkey.animal.health = monkey.animal.health + monkeyIncrease
	// var val float32
	// val = val + monkeyIncrease()

	// fmt.Printf("random %.2f/n", feedIncreasePercentage())
	// fmt.Printf("random %.2f/n", feedIncreasePercentage())
	fmt.Println(monkeyIncrease())
	fmt.Println(monkeyIncrease())

	monkeyIncrease2 := singleFeedValue(2)
	// val = val + monkeyIncrease2()
	fmt.Println(monkeyIncrease2())
	fmt.Println(monkeyIncrease2())
	fmt.Println(monkeyIncrease2())
	fmt.Println(monkeyIncrease2())

}
