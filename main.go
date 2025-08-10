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

type Change interface {
	calculate() Change
}
type MonkeyAlive struct {
	Health
}

type MonkeyDead struct {
	Health
}

func (val MonkeyAlive) calculate() Change {
	stuff := MonkeyDead{Health{val: 34}}
	return stuff
}

func (val MonkeyDead) calculate() Change {
	stuff := MonkeyAlive{Health{val: 99}}
	return stuff
}
func main() {
	project1 := FixedBilling{projectName: "Project 1", biddedAmount: 5000}
	project2 := FixedBilling{projectName: "Project 2", biddedAmount: 10000}
	project3 := TimeAndMaterial{projectName: "Project 3", noOfHours: 160, hourlyRate: 25}
	incomeStreams := []Income{project1, project2, project3}
	calculateNetIncome(incomeStreams)

	var m1 Change
	m1 = MonkeyAlive{Health{val: 345}}
	m1 = m1.calculate()
	fmt.Println(reflect.TypeOf(m1))
}
