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

func TestChangeFromLiveToDeadAndDeathAgain(t *testing.T) {
	var actual HealthChanger
	actual = MonkeyAliveSetHealth(32.0)
	actual = actual.DecreaseHealth(29.0)
	health := actual.getHealth()
	if health >= 30.0 {
		t.Errorf("actual type is greater than life limit")
	}
	//  another health decrease should not change health value
	m2 := actual.DecreaseHealth((29.0))
	if !nearlyEqual(actual.getHealth(), m2.getHealth(), 0.001) {
		t.Errorf("Should be no difference between %f and %f", actual, m2)
	}

	m3 := m2.DecreaseHealth((29.0))
	if !nearlyEqual(m3.getHealth(), m2.getHealth(), 0.001) {
		t.Errorf("Should be no difference between %f and %f", m3, m2)
	}
}

func TestFeedCanIncrease2Times(t *testing.T) {
	var actual HealthChanger
	actual = MonkeyAliveSetHealth(32.0)
	actual = actual.Feed(29.0)
	health := actual.getHealth()
	if health >= 30.0 {
		t.Errorf("actual type is greater than life limit")
	}
	//  another health decrease should not change health value
	m2 := actual.DecreaseHealth((29.0))
	if !nearlyEqual(actual.getHealth(), m2.getHealth(), 0.001) {
		t.Errorf("Should be no difference between %f and %f", actual, m2)
	}

	m3 := m2.DecreaseHealth((29.0))
	if !nearlyEqual(m3.getHealth(), m2.getHealth(), 0.001) {
		t.Errorf("Should be no difference between %f and %f", m3, m2)
	}
}
