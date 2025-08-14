package main

const elephantDeadLimit float64 = 70.0

type ElephantAlive struct {
	name   string
	animal Animal
}

func NewElephantAlive() *ElephantAlive {
	giraffe := new(ElephantAlive)
	giraffe.name = "Elephant Alive"
	giraffe.animal = *NewAnimal()
	return giraffe
}
func NewElephantAliveCopy(other *ElephantAlive) *ElephantAlive {
	return &ElephantAlive{name: other.name, animal: other.animal}
}

func ElephantAliveSetHealth(health float64) *ElephantAlive {
	giraffe := new(ElephantAlive)
	giraffe.name = "Elephant Alive"
	giraffe.animal = *NewAnimalSet(health)
	return giraffe
}

func (val ElephantAlive) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.getDeadLimit() {
		return ElephantCannotWalkSetHealth(val.animal.health)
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
	return elephantDeadLimit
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

type ElephantCannotWalk struct {
	name   string
	animal Animal
}

func NewElephantCannotWalk() *ElephantCannotWalk {
	giraffe := new(ElephantCannotWalk)
	giraffe.name = "Elephant CannotWalk"
	giraffe.animal = *NewAnimal()
	return giraffe
}
func NewElephantCannotWalkCopy(other *ElephantCannotWalk) *ElephantCannotWalk {
	return &ElephantCannotWalk{name: other.name, animal: other.animal}
}

func ElephantCannotWalkSetHealth(health float64) *ElephantCannotWalk {
	giraffe := new(ElephantCannotWalk)
	giraffe.name = "Elephant CannotWalk"
	giraffe.animal = *NewAnimalSet(health)
	return giraffe
}

func (val ElephantCannotWalk) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.getDeadLimit() {
		return NewElephantDead(val.animal.health)
	}
	return ElephantAliveSetHealth(val.animal.health)
}

func (val ElephantCannotWalk) Feed(percentage int) HealthChanger {
	val.animal.health = val.animal.health + val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health > 100.0 {
		val.animal.health = 100.0
	}
	return ElephantCannotWalkSetHealth(val.animal.health)
}

func (val ElephantCannotWalk) getHealth() float64 {
	return val.animal.health
}

func (val ElephantCannotWalk) getDeadLimit() float64 {
	return elephantDeadLimit
}

func (val ElephantCannotWalk) MoreFeed(addFeed increaseHealthType) HealthChanger {
	feed := addFeed()
	ret := val.Feed(int(feed))
	return ret
}
func (val ElephantCannotWalk) LessHealth() HealthChanger {
	reduction := ReduceHealth()
	return val.DecreaseHealth(reduction)
}

type ElephantDead struct {
	name   string
	animal Animal
}

func NewElephantDead(health float64) *ElephantDead {
	giraffe := new(ElephantDead)
	giraffe.name = "Elephant Dead"
	giraffe.animal = *NewAnimalSet(health)
	return giraffe
}
func NewElephantDeadCopy(other *ElephantDead) *ElephantDead {
	return &ElephantDead{name: other.name, animal: other.animal}
}

func (val ElephantDead) DecreaseHealth(percentage int) HealthChanger {
	giraffe := new(ElephantDead)
	giraffe.name = "Elephant Dead"
	giraffe.animal = val.animal
	return giraffe
}
func (val ElephantDead) Feed(percentage int) HealthChanger {
	giraffe := new(ElephantDead)
	giraffe.name = "Elephant Dead"
	giraffe.animal = val.animal
	return giraffe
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
	return elephantDeadLimit
}
