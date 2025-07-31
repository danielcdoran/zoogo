package main

import "fmt"

// Define states
type Health float32

type HealthStatus int

const (
	Alive HealthStatus = iota
	Dead
)

type Animal struct {
	health       Health
	healthStatus HealthStatus
}

func (b Animal) getHealth() Health {
	return b.health
}

type Monkey struct {
	animal Animal
}

// Context struct
// type Monkey struct {
// 	health       Health
// 	healthStatus HealthStatus
// }

func (monkey *Monkey) DecreaseHealth() {
	if monkey.animal.healthStatus == Alive {
		monkey.animal.health = monkey.animal.health - 1.0
		fmt.Printf("monkey health decreased to %v.\n", monkey.animal.health)
	} else {
		fmt.Println("Animal is already dead")
		return
	}
	// Might have died in the transition
	if monkey.animal.health <= 0.0 {
		monkey.animal.healthStatus = Dead
		fmt.Println("Animal has died")
	}

}

func main() {
	monkey := Monkey{Animal{health: 3.0, healthStatus: Alive}}

	monkey.DecreaseHealth()
	monkey.DecreaseHealth()
	monkey.DecreaseHealth()
	monkey.DecreaseHealth()
}
