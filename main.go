package main

import "fmt"

// Define states
type FanSpeed int

const (
	Off FanSpeed = iota
	Low
	Medium
	High
)

// Context struct
type FanController struct {
	speed FanSpeed
}

func (fc *FanController) IncreaseSpeed() {
	if fc.speed < High {
		fc.speed++
		fmt.Printf("Fan speed increased to %v.\n", fc.speed)
	} else {
		fmt.Println("Fan is already at maximum speed.")
	}
}

func (fc *FanController) DecreaseSpeed() {
	if fc.speed > Off {
		fc.speed--
		fmt.Printf("Fan speed decreased to %v.\n", fc.speed)
	} else {
		fmt.Println("Fan is already off.")
	}
}

func main() {
	fan := FanController{speed: Off}

	fan.IncreaseSpeed()
	fan.IncreaseSpeed()
	fan.DecreaseSpeed()
	fan.DecreaseSpeed()
	fan.DecreaseSpeed()
}
