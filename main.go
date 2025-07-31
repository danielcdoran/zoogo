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

func (fc *Monkey) DecreaseHealth() {
	if fc.animal.healthStatus == Alive {
		fc.animal.health = fc.animal.health - 1.0
		fmt.Printf("Fan health decreased to %v.\n", fc.animal.health)
	} else {
		fmt.Println("Animal is already dead")
		return
	}
	// Might have died in the transition
	if fc.animal.health <= 0.0 {
		fc.animal.healthStatus = Dead
		fmt.Println("Animal has died")
	}

}

func main() {
	fan := Monkey{Animal{health: 3.0, healthStatus: Alive}}

	fan.DecreaseHealth()
	fan.DecreaseHealth()
	fan.DecreaseHealth()
	fan.DecreaseHealth()
}
