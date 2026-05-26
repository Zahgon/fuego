package types

type WhenToEat string

const (
	WhenToEatNone    WhenToEat = "-"
	WhenToEatStarter WhenToEat = "starter" // entrée
	WhenToEatDish    WhenToEat = "dish"    // plat
	WhenToEatDessert WhenToEat = "dessert" // dessert
)

// WhenToEatValues is a slice of all valid WhenToEats
var WhenToEatValues = []WhenToEat{
	WhenToEatNone,
	WhenToEatStarter,
	WhenToEatDish,
	WhenToEatDessert,
}

type InvalidWhenToEatError struct {
	WhenToEat WhenToEat
}

func (e InvalidWhenToEatError) Error() string { _ = "STUB: not implemented"; return "" }

func (u WhenToEat) Valid() bool { _ = "STUB: not implemented"; return false }
