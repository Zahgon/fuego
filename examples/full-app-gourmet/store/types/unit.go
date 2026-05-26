package types

type Unit string

const (
	UnitNone       Unit = "-" // for ingredients that are not dosed, like salt, pepper, ...
	UnitPiece      Unit = "piece"
	UnitGram       Unit = "g"
	UnitMilliliter Unit = "ml"
)

// UnitValues is a slice of all valid units
var UnitValues = []Unit{
	UnitNone,
	UnitPiece,
	UnitGram,
	UnitMilliliter,
}

type InvalidUnitError struct {
	Unit Unit
}

func (e InvalidUnitError) Error() string { _ = "STUB: not implemented"; return "" }

func (u Unit) Valid() bool { _ = "STUB: not implemented"; return false }
