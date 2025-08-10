package main

import (
	"fmt"
	"reflect"
)

type Income interface {
	calculate() int
	source() string
}

type FixedBilling struct {
	projectName  string
	biddedAmount int
}

type TimeAndMaterial struct {
	projectName string
	noOfHours   int
	hourlyRate  int
}

type Time struct {
	TimeAndMaterial
}

func (fb FixedBilling) calculate() int {
	fmt.Println("fixed billing")
	return fb.biddedAmount
}

func (fb FixedBilling) source() string {
	return fb.projectName
}

func (tm TimeAndMaterial) calculate() int {
	fmt.Println("Tiem and material")
	return tm.noOfHours * tm.hourlyRate
}

func (tm TimeAndMaterial) source() string {
	return tm.projectName
}

func calculateNetIncome(ic []Income) {
	var netincome int = 0
	for _, income := range ic {
		fmt.Printf("Income From %s = $%d\n", income.source(), income.calculate())
		netincome += income.calculate()
	}
	fmt.Printf("Net income of organization = $%d", netincome)
}

type Health struct {
	val int
}

type HealthChanger interface {
	DecreaseHealth() HealthChanger
}
type MonkeyAlive struct {
	health int
}

type MonkeyDead struct {
	health int
}

func (val MonkeyAlive) DecreaseHealth() HealthChanger {
	stuff := MonkeyDead{health: 34}
	return stuff
}

func (val MonkeyDead) DecreaseHealth() HealthChanger {
	stuff := MonkeyAlive{health: 67}
	return stuff
}
func main() {
	project1 := FixedBilling{projectName: "Project 1", biddedAmount: 5000}
	project2 := FixedBilling{projectName: "Project 2", biddedAmount: 10000}
	project3 := TimeAndMaterial{projectName: "Project 3", noOfHours: 160, hourlyRate: 25}
	incomeStreams := []Income{project1, project2, project3}
	calculateNetIncome(incomeStreams)

	var m1 HealthChanger
	m1 = MonkeyAlive{health: 345}
	m1 = m1.DecreaseHealth()
	fmt.Println(reflect.TypeOf(m1))
}
