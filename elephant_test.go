package main

import (
	"fmt"
	"testing"
)

func TestElephantChangeFromLiveToUnableToWalkToDead(t *testing.T) {
	var actual HealthChanger
	actual = ElephantAliveSetHealth(80.0)
	actual = actual.DecreaseHealth(29.0)
	health := actual.getHealth()
	if health >= elephantDeadLimit { //actual.animal.getDeadLimit()
		t.Errorf("actual type is greater than life limit")
	}
	t2 := fmt.Sprintf("%T", actual)
	if t2 != "*main.ElephantCannotWalk" {
		t.Errorf("actual type is  %T not ElephantCannotWalk", actual)
	}
	//  another health decrease should make it dead
	actual = actual.DecreaseHealth((29.0))
	t2 = fmt.Sprintf("%T", actual)
	if t2 != "*main.ElephantDead" {
		t.Errorf("actual type is  %T not ElephantDead", actual)
	}
}

func TestElephantLiveToCannotWalkToAlive(t *testing.T) {
	var actual HealthChanger
	actual = ElephantAliveSetHealth(80.0)
	actual = actual.DecreaseHealth(29.0)
	health := actual.getHealth()
	if health >= elephantDeadLimit { //actual.animal.getDeadLimit()
		t.Errorf("actual type is greater than life limit")
	}
	t2 := fmt.Sprintf("%T", actual)
	if t2 != "*main.ElephantCannotWalk" {
		t.Errorf("actual type is  %T not ElephantCannotWalk", actual)
	}
	//  another health decrease should make it dead
	var increase float64 = 29.0
	// increase = 29
	actual = actual.MoreFeed(29.0)
	t2 = fmt.Sprintf("%T", actual)
	if t2 != "*main.ElephantDead" {
		t.Errorf("actual type is  %T not ElephantDead", actual)
	}
}

func TestElephantClosureSingleValueMultipleCalls(t *testing.T) {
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

func TestElephantCannotWalk(t *testing.T) {
	initialHealth := 75.0
	var actual HealthChanger
	actual = ElephantAliveSetHealth(initialHealth)
	feed := singleFeedValue()
	actual = actual.MoreFeed(feed)
	if actual.getHealth() <= elephantDeadLimit {
		t.Errorf("Health %f should have be lower than initial %f it has been set to", actual.getHealth(), elephantDeadLimit)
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
