package main

import "testing"

// func TestAnimalSetAs100(t *testing.T) {
// 	actual := Animal{100.0}.getHealth()
// 	expected := float32(100.0)
// 	if expected != actual {
// 		t.Errorf("got %f, expected %f", actual, expected)
// 	}
// }

// func TestMonkeyHealth(t *testing.T) {
// 	monkey := Monkey{Animal{100.0}}
// 	actual := monkey.animal.getHealth()
// 	expected := float32(100.0)
// 	if expected != actual {
// 		t.Errorf("got %f, expected %f", actual, expected)
// 	}
// }

func TestRandomHealthPercentage(t *testing.T) {
	actual := reduceHealth()
	if actual < 0 || actual > 20 {
		t.Errorf("got %d, expected between 0  and 20", actual)
	}
}

func TestDecreaseHealth(t *testing.T) {
	percentage := 20
	actual := Monkey{Animal{health: 100.0, healthStatus: Alive}}
	actual.DecreaseHealth(percentage)
	expected := Monkey{Animal{health: 80.0, healthStatus: Alive}}
	if actual != expected {
		t.Errorf("expected and actual are different")
	}
}
