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
	health Health
}

// Context struct
type Monkey struct {
	health       Health
	healthStatus HealthStatus
}

func (fc *Monkey) DecreaseHealth() {
	if fc.healthStatus == Alive {
		fc.health = fc.health - 1.0
		fmt.Printf("Fan health decreased to %v.\n", fc.health)
	} else {
		fmt.Println("Animal is already dead")
		return
	}
	// Might have died in the transition
	if fc.health <= 0.0 {
		fc.healthStatus = Dead
		fmt.Println("Animal has died")
	}

}

func main() {
	fan := Monkey{health: 3.0}

	fan.DecreaseHealth()
	fan.DecreaseHealth()
	fan.DecreaseHealth()
	fan.DecreaseHealth()
}
