package main

const monkeyDeadLimit float64 = 30.0

type MonkeyAlive struct {
	name   string
	animal Animal
}

func NewMonkeyAlive() *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.name = "Monkey Alive"
	monkey.animal = *NewAnimal()
	return monkey
}
func NewMonkeyAliveCopy(other *MonkeyAlive) *MonkeyAlive {
	return &MonkeyAlive{name: other.name, animal: other.animal}
}

func MonkeyAliveSetHealth(health float64) *MonkeyAlive {
	monkey := new(MonkeyAlive)
	monkey.name = "Monkey Alive"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}

func (val MonkeyAlive) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.getDeadLimit() {
		return NewMonkeyDead(val.animal.health)
	}
	return MonkeyAliveSetHealth(val.animal.health)
}

func (val MonkeyAlive) Feed(percentage int) HealthChanger {
	val.animal.health = val.animal.health + val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health > 100.0 {
		val.animal.health = 100.0
	}
	return MonkeyAliveSetHealth(val.animal.health)
}

func (val MonkeyAlive) getHealth() float64 {
	return val.animal.health
}

func (val MonkeyAlive) getDeadLimit() float64 {
	return monkeyDeadLimit
}

func (val MonkeyAlive) MoreFeed(addFeed increaseHealthType) HealthChanger {
	feed := addFeed()
	ret := val.Feed(int(feed))
	return ret
}
func (val MonkeyAlive) LessHealth() HealthChanger {
	reduction := ReduceHealth()
	return val.DecreaseHealth(reduction)
}

type MonkeyDead struct {
	health float64
	name   string
	animal Animal
}

func NewMonkeyDead(health float64) *MonkeyDead {
	monkey := new(MonkeyDead)
	monkey.name = "Monkey Dead"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}
func NewMonkeyDeadCopy(other *MonkeyDead) *MonkeyDead {
	return &MonkeyDead{name: other.name, animal: other.animal}
}

func (val MonkeyDead) DecreaseHealth(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.name = "Monkey Dead"
	monkey.animal = val.animal
	return monkey
}
func (val MonkeyDead) Feed(percentage int) HealthChanger {
	monkey := new(MonkeyDead)
	monkey.health = val.health
	monkey.name = "Monkey Dead"
	monkey.animal = val.animal
	return monkey
}

func (val MonkeyDead) getHealth() float64 {
	return val.animal.health
}

func (val MonkeyDead) MoreFeed(addFeed increaseHealthType) HealthChanger {
	return NewMonkeyDeadCopy(&val)
}
func (val MonkeyDead) LessHealth() HealthChanger {
	return NewMonkeyDeadCopy(&val)
}
func (val MonkeyDead) getDeadLimit() float64 {
	return monkeyDeadLimit
}
