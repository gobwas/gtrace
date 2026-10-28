package test

//go:generate gtrace -v -tag gtrace

// GenericBuildTagTrace exercises the stub generation of a generic trace: its
// stubs return zero values inline, since no package-level stub can name a
// type parameter.
//
//gtrace:gen
//gtrace:set context
//gtrace:set shortcut
type GenericBuildTagTrace[T any] struct {
	OnValue func(T) func(T)
	OnPair  func(prev, next T)
}
