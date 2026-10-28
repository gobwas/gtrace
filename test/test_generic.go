package test

//go:generate gtrace -v

// GenericTrace is a trace over a type parameter: its hooks take and return
// values of T, and its context helpers and shortcuts are generic functions.
//
//gtrace:gen
//gtrace:set context
//gtrace:set shortcut
type GenericTrace[T any] struct {
	OnValue func(T) func(T)
	OnPair  func(prev, next T)
	OnPtr   func(*GenericEvent[T])
}

// GenericEvent is a generic payload a hook takes by pointer.
type GenericEvent[T any] struct {
	Kind string
	Prev T
	Curr T
}

// GenericOuterTrace composes an instantiated generic trace as a field.
//
//gtrace:gen
type GenericOuterTrace struct {
	Inner   GenericTrace[int]
	OnOuter func()
}
