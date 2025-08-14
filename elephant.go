package main

const elephantDeadLimit float64 = 70.0

type ElephantAlive struct {
	name   string
	animal Animal
}

func NewElephantAlive() *ElephantAlive {
	monkey := new(ElephantAlive)
	monkey.name = "Elephant Alive"
	monkey.animal = *NewAnimal()
	return monkey
}
func NewElephantAliveCopy(other *ElephantAlive) *ElephantAlive {
	return &ElephantAlive{name: other.name, animal: other.animal}
}

func ElephantAliveSetHealth(health float64) *ElephantAlive {
	monkey := new(ElephantAlive)
	monkey.name = "Elephant Alive"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}

func (val ElephantAlive) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.getDeadLimit() {
		return NewElephantDead(val.animal.health)
	}
	return ElephantAliveSetHealth(val.animal.health)
}

func (val ElephantAlive) Feed(percentage int) HealthChanger {
	val.animal.health = val.animal.health + val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health > 100.0 {
		val.animal.health = 100.0
	}
	return ElephantAliveSetHealth(val.animal.health)
}

func (val ElephantAlive) getHealth() float64 {
	return val.animal.health
}

func (val ElephantAlive) getDeadLimit() float64 {
	return monkeyDeadLimit
}

func (val ElephantAlive) MoreFeed(addFeed increaseHealthType) HealthChanger {
	feed := addFeed()
	ret := val.Feed(int(feed))
	return ret
}
func (val ElephantAlive) LessHealth() HealthChanger {
	reduction := ReduceHealth()
	return val.DecreaseHealth(reduction)
}

type ElephantDead struct {
	name   string
	animal Animal
}

func NewElephantDead(health float64) *ElephantDead {
	monkey := new(ElephantDead)
	monkey.name = "Elephant Dead"
	monkey.animal = *NewAnimalSet(health)
	return monkey
}
func NewElephantDeadCopy(other *ElephantDead) *ElephantDead {
	return &ElephantDead{name: other.name, animal: other.animal}
}

func (val ElephantDead) DecreaseHealth(percentage int) HealthChanger {
	monkey := new(ElephantDead)
	monkey.name = "Elephant Dead"
	monkey.animal = val.animal
	return monkey
}
func (val ElephantDead) Feed(percentage int) HealthChanger {
	monkey := new(ElephantDead)
	monkey.name = "Elephant Dead"
	monkey.animal = val.animal
	return monkey
}

func (val ElephantDead) getHealth() float64 {
	return val.animal.health
}

func (val ElephantDead) MoreFeed(addFeed increaseHealthType) HealthChanger {
	return NewElephantDeadCopy(&val)
}
func (val ElephantDead) LessHealth() HealthChanger {
	return NewElephantDeadCopy(&val)
}
func (val ElephantDead) getDeadLimit() float64 {
	return monkeyDeadLimit
}
