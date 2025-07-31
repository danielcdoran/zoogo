package main

import (
	"fmt"
	"math/rand"
)

// Define states
type Health float32

type HealthStatus int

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

type Monkey struct {
	animal Animal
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

func main() {
	monkey := Monkey{Animal{health: InitialHealth, healthStatus: InitialHealthStatus}}
	decrease := reduceHealth()
	monkey.DecreaseHealth(decrease)
	monkey.DecreaseHealth(decrease)
	monkey.DecreaseHealth(decrease)
	monkey.DecreaseHealth(decrease)
}
