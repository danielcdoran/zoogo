package main

const giraffeDeadLimit float64 = 50.0

type GiraffeAlive struct {
	name   string
	animal Animal
}

func NewGiraffeAlive() *GiraffeAlive {
	giraffe := new(GiraffeAlive)
	giraffe.name = "Giraffe Alive"
	giraffe.animal = *NewAnimal()
	return giraffe
}
func NewGiraffeAliveCopy(other *GiraffeAlive) *GiraffeAlive {
	return &GiraffeAlive{name: other.name, animal: other.animal}
}

func GiraffeAliveSetHealth(health float64) *GiraffeAlive {
	giraffe := new(GiraffeAlive)
	giraffe.name = "Giraffe Alive"
	giraffe.animal = *NewAnimalSet(health)
	return giraffe
}

func (val GiraffeAlive) DecreaseHealth(percentage int) HealthChanger {
	val.animal.health = val.animal.health - val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health <= val.getDeadLimit() {
		return NewGiraffeDead(val.animal.health)
	}
	return GiraffeAliveSetHealth(val.animal.health)
}

func (val GiraffeAlive) Feed(percentage int) HealthChanger {
	val.animal.health = val.animal.health + val.animal.health*float64(percentage)/float64(100.0)
	if val.animal.health > 100.0 {
		val.animal.health = 100.0
	}
	return GiraffeAliveSetHealth(val.animal.health)
}

func (val GiraffeAlive) getHealth() float64 {
	return val.animal.health
}

func (val GiraffeAlive) getDeadLimit() float64 {
	return giraffeDeadLimit
}

func (val GiraffeAlive) MoreFeed(addFeed increaseHealthType) HealthChanger {
	feed := addFeed()
	ret := val.Feed(int(feed))
	return ret
}
func (val GiraffeAlive) LessHealth() HealthChanger {
	reduction := ReduceHealth()
	return val.DecreaseHealth(reduction)
}

type GiraffeDead struct {
	health float64
	name   string
	animal Animal
}

func NewGiraffeDead(health float64) *GiraffeDead {
	giraffe := new(GiraffeDead)
	giraffe.name = "Giraffe Dead"
	giraffe.animal = *NewAnimalSet(health)
	return giraffe
}
func NewGiraffeDeadCopy(other *GiraffeDead) *GiraffeDead {
	return &GiraffeDead{name: other.name, animal: other.animal}
}

func (val GiraffeDead) DecreaseHealth(percentage int) HealthChanger {
	giraffe := new(GiraffeDead)
	giraffe.name = "Giraffe Dead"
	giraffe.animal = val.animal
	return giraffe
}
func (val GiraffeDead) Feed(percentage int) HealthChanger {
	giraffe := new(GiraffeDead)
	giraffe.health = val.health
	giraffe.name = "Giraffe Dead"
	giraffe.animal = val.animal
	return giraffe
}

func (val GiraffeDead) getHealth() float64 {
	return val.animal.health
}

func (val GiraffeDead) MoreFeed(addFeed increaseHealthType) HealthChanger {
	return NewGiraffeDeadCopy(&val)
}
func (val GiraffeDead) LessHealth() HealthChanger {
	return NewGiraffeDeadCopy(&val)
}
func (val GiraffeDead) getDeadLimit() float64 {
	return giraffeDeadLimit
}
