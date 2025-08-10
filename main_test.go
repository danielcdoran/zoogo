package main

import (
	"testing"
)

func TestRandomHealthPercentage(t *testing.T) {
	val := float64(reduceHealth())

	if val < 0.0 || val > 20.0 {
		t.Errorf("actual random percentage of %f is outside expected 0to 20.0", val)
	}
}

// func TestDecreaseHealth(t *testing.T) {
// 	percentage := 20
// 	// actual := Monkey{animal: Animal{health: 100.0, healthStatus: Alive}}
// 	// actual := NewMonkeyAlive()
// 	actual := NewMonkeyAlive().DecreaseHealth(percentage)
// 	// expected := Monkey{animal: Animal{health: 80.0, healthStatus: Alive}}
// 	expected := MonkeyAliveSetHealth(80.0)
// 	expected.health = 80.0

// 	if !nearlyEqual(float64    ), float64(expected.health), 0.001) {
// 		t.Errorf("expected and actual are different")
// 	}
// }

func TestDecreaseHealthAndChangeToDeath(t *testing.T) {
	percentage := 20
	actual := Monkey{animal: Animal{health: 38.0, healthStatus: Alive}}
	actual.DecreaseHealth(percentage)
	actual.DecreaseHealth(percentage)
	var expected HealthStatus = Dead
	if actual.animal.healthStatus != expected {
		t.Errorf("expected and actual are different")
	}
}

func TestHealthPercentageIncrease(t *testing.T) {
	percentage := feedIncreasePercentage()

	if percentage < minFeedIncrease || percentage > maxFeedIncrease {
		t.Errorf("expected feed range is wrong")
	}
}

func Test2CallsToRandomFeedAreSame(t *testing.T) {

	monkeyIncrease := singleFeedValue()
	expected := monkeyIncrease()
	actual := monkeyIncrease()

	if actual != expected {
		t.Errorf("actual is %f expected %f", actual, expected)
	}
}

func Test2CallsToDifferentRandomFeedAreDifferent(t *testing.T) {

	monkeyIncrease1 := singleFeedValue()
	monkeyIncrease2 := singleFeedValue()
	expected := monkeyIncrease1()
	actual := monkeyIncrease2()

	if actual == expected {
		t.Errorf("actual is %f expected %f", actual, expected)
	}
}
func Test2CallsToSameRandomFeedAreDifferent(t *testing.T) {

	monkeyIncrease1 := singleFeedValue()
	monkeyIncrease2 := singleFeedValue()
	expected := monkeyIncrease1()
	actual := monkeyIncrease2()

	if actual == expected {
		t.Errorf("actual is %f expected %f", actual, expected)
	}
}

func TestIncreeaseHealth(t *testing.T) {
	percentageIncrease := float64(20.0)
	actual := Monkey{animal: Animal{health: 50.0, healthStatus: Alive}}
	actual.Feed(percentageIncrease)
	expected := Monkey{animal: Animal{health: 60.0, healthStatus: Alive}}
	if actual != expected {
		t.Errorf("expected and actual are different")
	}
}

func TestAfterIncreaseMaxHealthIs100Increase(t *testing.T) {
	percentageIncrease := float64(50.0)
	actual := Monkey{animal: Animal{health: 580.0, healthStatus: Alive}}
	actual.Feed(percentageIncrease)
	expected := Monkey{animal: Animal{health: 100.0, healthStatus: Alive}}
	if actual != expected {
		t.Errorf("expected and actual are different")
	}
}
