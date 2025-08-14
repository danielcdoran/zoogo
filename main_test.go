package main

import (
	"testing"
)

func TestRandomHealthPercentage(t *testing.T) {
	val := float64(ReduceHealth())
	if val < 0.0 || val > 20.0 {
		t.Errorf("actual random percentage of %f is outside expected 0to 20.0", val)
	}
}

func TestChangeFromLiveToDeadAndDeathAgain(t *testing.T) {
	var actual HealthChanger
	actual = MonkeyAliveSetHealth(32.0)
	actual = actual.DecreaseHealth(29.0)
	health := actual.getHealth()
	if health >= 30.0 { //actual.animal.getDeadLimit()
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

func TestFeedCanIncrease2TimesNotAbove100(t *testing.T) {
	var actual HealthChanger
	actual = MonkeyAliveSetHealth(90.0)
	actual = actual.Feed(29.0)
	actualHealth := actual.getHealth()
	expectedHealth := 100.0
	if !nearlyEqual(actualHealth, 100.0, 0.001) {
		t.Errorf("Health %f should have been set to %f", actualHealth, expectedHealth)
	}

	health3rd := actual.Feed((29.0))
	if !nearlyEqual(health3rd.getHealth(), expectedHealth, 0.001) {
		t.Errorf("Health %f should have been set to %f", health3rd, expectedHealth)
	}
}

func TestClosureSingleValueMultipleCalls(t *testing.T) {
	feed := singleFeedValue()
	feed1 := feed()
	feed2 := feed()
	feed3 := feed()

	if !nearlyEqual(feed1, feed2, 0.001) {
		t.Errorf("Closure feed1 %f should have same value as feed2 %f", feed1, feed2)
	}
	if !nearlyEqual(feed2, feed3, 0.001) {
		t.Errorf("Closure feed1 %f should have same value as feed2 %f", feed2, feed3)
	}
}

func TestMoreFeed(t *testing.T) {
	initialHealth := 50.0
	var actual HealthChanger
	actual = MonkeyAliveSetHealth(50.0)
	feed := singleFeedValue()
	actual = actual.MoreFeed(feed)
	if actual.getHealth() <= 50.0 {
		t.Errorf("Health %f should have be lower than initial (50) it has been set to", actual.getHealth())
	}
	actual2 := actual.MoreFeed(feed)
	if actual2.getHealth() <= 50.0 {
		t.Errorf("Health %f should have be lower than initial (50) it has been set to", actual.getHealth())
	}
	ratio1 := actual.getHealth() / initialHealth
	ratio2 := actual2.getHealth() / actual.getHealth()
	if !nearlyEqual(ratio1, ratio2, 0.001) {
		t.Errorf("Ratio between initial and first feed (%f) is different from next feed %f", ratio1, ratio2)
	}
}
