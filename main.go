package main

import (
	"fmt"
	"log"
)

/* ---------- State interface ---------- */

type State interface {
	approve() error
	refund() error
}

/* ---------- Context ---------- */

type Order struct {
	// singleton state objects
	unknown    State
	checkout   State
	inProgress State
	succeed    State
	canceled   State

	currentState State
	id           string
}

func newOrder(id string) *Order {
	o := &Order{id: id}
	// create concrete states, each holds a back‑pointer to the context
	o.unknown = &unknownState{o}
	o.checkout = &checkoutState{o}
	o.inProgress = &inProgressState{o}
	o.succeed = &succeedState{o}
	o.canceled = &canceledState{o}

	o.setState(o.unknown) // initial state
	return o
}

/* -- context helpers that delegate to state -- */

func (o *Order) approve() error { return o.currentState.approve() }
func (o *Order) refund() error  { return o.currentState.refund() }

func (o *Order) setState(s State) {
	o.currentState = s
	fmt.Printf("🟢  Order %s switched to %T\n", o.id, s)
}

/* ---------- Concrete states ---------- */

/* 1. unknown -------------------------------------------------------------- */
type unknownState struct{ order *Order }

func (s *unknownState) approve() error {
	fmt.Println("details confirmed, moving to checkout")
	s.order.setState(s.order.checkout)
	return nil
}
func (s *unknownState) refund() error {
	return fmt.Errorf("cannot refund: order not created yet")
}

/* 2. checkout ------------------------------------------------------------- */
type checkoutState struct{ order *Order }

func (s *checkoutState) approve() error {
	fmt.Println("payment started")
	s.order.setState(s.order.inProgress)
	return nil
}
func (s *checkoutState) refund() error {
	s.order.setState(s.order.canceled)
	return nil
}

/* 3. inProgress ----------------------------------------------------------- */
type inProgressState struct{ order *Order }

func (s *inProgressState) approve() error {
	fmt.Println("order fulfilled")
	s.order.setState(s.order.succeed)
	return nil
}
func (s *inProgressState) refund() error {
	fmt.Println("cancelling in‑progress order")
	s.order.setState(s.order.canceled)
	return nil
}

/* 4. succeed -------------------------------------------------------------- */
type succeedState struct{ order *Order }

func (s *succeedState) approve() error {
	return fmt.Errorf("order already succeeded")
}
func (s *succeedState) refund() error {
	fmt.Println("refund processed")
	s.order.setState(s.order.canceled)
	return nil
}

/* 5. canceled ------------------------------------------------------------- */
type canceledState struct{ order *Order }

func (s *canceledState) approve() error {
	return fmt.Errorf("cannot approve: order is canceled")
}
func (s *canceledState) refund() error {
	return fmt.Errorf("order already canceled / refunded")
}

/* ---------- Demo ---------- */

func main() {
	o := newOrder("ORD‑42")

	// happy path
	if err := o.approve(); err != nil {
		log.Fatal(err)
	} // unknown -> checkout
	if err := o.approve(); err != nil {
		log.Fatal(err)
	} // checkout -> inProgress
	if err := o.approve(); err != nil {
		log.Fatal(err)
	} // inProgress -> succeed

	// now refund it
	if err := o.refund(); err != nil {
		log.Fatal(err)
	} // succeed -> canceled

	// try an invalid transition
	if err := o.approve(); err != nil {
		fmt.Println("expected error:", err)
	}
}
