package main

import (
	"testing"
)

func TestRandomHealthPercentage(t *testing.T) {
	actual := reduceHealth()
	if actual < 0 || actual > 20 {
		t.Errorf("got %d, expected between 0  and 20", actual)
	}
}

func TestDecreaseHealth(t *testing.T) {
	percentage := 20
	actual := Monkey{animal: Animal{health: 100.0, healthStatus: Alive}}
	actual.DecreaseHealth(percentage)
	expected := Monkey{animal: Animal{health: 80.0, healthStatus: Alive}}
	if actual != expected {
		t.Errorf("expected and actual are different")
	}
}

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

func TestRandomDifferent(t *testing.T) {

	expected := health2(singleFeedValue())
	actual := health2(singleFeedValue())

	if float32(actual) == float32(expected) {
		t.Errorf("actual is %f expected %f", actual, expected)
	}
}
