package test

import (
	"context"
	"reflect"
	"testing"
)

func TestReturnedTrace(t *testing.T) {
	var called bool
	trace := TraceReturningTrace{
		OnReturnedTrace: func() ReturnedTrace {
			return ReturnedTrace{
				OnSomething: func(a, b int) {
					called = true
				},
			}
		},
	}
	trace.onReturnedTrace().onSomething(1, 2)
	if !called {
		t.Fatalf("not called")
	}
}

func TestConditional(t *testing.T) {
	var called bool
	trace := ConditionalBuildTrace{
		OnSomething: func() {
			called = true
		},
	}
	trace.onSomething()
	if !called {
		t.Fatalf("not called")
	}
}

func TestCompose(t *testing.T) {
	var act []string
	called := func(name, arg string) {
		act = append(act, name+":"+arg)
	}
	for _, test := range []struct {
		name string
		a    Trace
		b    Trace
		exp  []string
	}{
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return nil
				},
			},
			b: Trace{},

			exp: []string{
				"a:start",
			},
		},
		{
			a: Trace{},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return nil
				},
			},
			exp: []string{
				"b:start",
			},
		},
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return nil
				},
			},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return nil
				},
			},
			exp: []string{
				"a:start",
				"b:start",
			},
		},
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return func(s string) {
						called("a", s)
					}
				},
			},
			b: Trace{},

			exp: []string{
				"a:start",
				"a:done",
			},
		},
		{
			a: Trace{},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return func(s string) {
						called("b", s)
					}
				},
			},
			exp: []string{
				"b:start",
				"b:done",
			},
		},
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return func(s string) {
						called("a", s)
					}
				},
			},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return func(s string) {
						called("b", s)
					}
				},
			},
			exp: []string{
				"a:start",
				"b:start",
				"a:done",
				"b:done",
			},
		},
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return func(s string) {
						called("a", s)
					}
				},
			},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return nil
				},
			},
			exp: []string{
				"a:start",
				"b:start",
				"a:done",
			},
		},
		{
			a: Trace{
				OnTest: func(s string) func(string) {
					called("a", s)
					return nil
				},
			},
			b: Trace{
				OnTest: func(s string) func(string) {
					called("b", s)
					return func(s string) {
						called("b", s)
					}
				},
			},
			exp: []string{
				"a:start",
				"b:start",
				"b:done",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Cleanup(func() {
				act = nil
			})
			c := test.a.Compose(test.b)
			done := c.onTest(context.Background(), "start")
			done("done")

			if exp := test.exp; !reflect.DeepEqual(act, exp) {
				t.Fatalf("unexpected calls: %v; want %v", act, exp)
			}
		})
	}
}

func TestComposeField(t *testing.T) {
	var act []string
	called := func(name string) {
		act = append(act, name)
	}
	for _, test := range []struct {
		name string
		a    OuterTrace
		b    OuterTrace
		exp  []string
	}{
		{
			name: "both inner and outer from a",
			a: OuterTrace{
				Inner:   InnerTrace{OnInner: func() { called("a:inner") }},
				OnOuter: func() { called("a:outer") },
			},
			b:   OuterTrace{},
			exp: []string{"a:inner", "a:outer"},
		},
		{
			name: "both inner and outer from b",
			a:    OuterTrace{},
			b: OuterTrace{
				Inner:   InnerTrace{OnInner: func() { called("b:inner") }},
				OnOuter: func() { called("b:outer") },
			},
			exp: []string{"b:inner", "b:outer"},
		},
		{
			name: "inner and outer from both a and b",
			a: OuterTrace{
				Inner:   InnerTrace{OnInner: func() { called("a:inner") }},
				OnOuter: func() { called("a:outer") },
			},
			b: OuterTrace{
				Inner:   InnerTrace{OnInner: func() { called("b:inner") }},
				OnOuter: func() { called("b:outer") },
			},
			exp: []string{"a:inner", "b:inner", "a:outer", "b:outer"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Cleanup(func() { act = nil })
			c := test.a.Compose(test.b)
			c.Inner.onInner()
			c.onOuter()
			if exp := test.exp; !reflect.DeepEqual(act, exp) {
				t.Fatalf("unexpected calls: %v; want %v", act, exp)
			}
		})
	}
}

func TestShortcutPerFieldTrace(t *testing.T) {
	var called bool
	t0 := ShortcutPerFieldTrace{
		OnFoo: func() {
			called = true
		},
	}
	shortcutPerFieldTraceOnFoo(t0)
	if !called {
		t.Fatalf("hook wasn't called")
	}
}

func TestBuildTagTrace(t *testing.T) {
	t0 := BuildTagTrace{
		OnSomethingA: func() func() {
			panic("must not be called")
		},
		OnSomethingB: func(int8, int16) func(int32, int64) {
			panic("must not be called")
		},
		OnSomethingC: func(Type) func(Type) {
			panic("must not be called")
		},
	}
	t1 := BuildTagTrace{
		OnSomethingA: func() func() {
			panic("must not be called")
		},
		OnSomethingB: func(int8, int16) func(int32, int64) {
			panic("must not be called")
		},
		OnSomethingC: func(Type) func(Type) {
			panic("must not be called")
		},
	}
	trace := t0.Compose(t1)
	trace.onSomethingA(context.Background())()
	trace.onSomethingB(context.Background(), 1, 2)(3, 4)
	trace.onSomethingC(context.Background(), Type{})(Type{})
}

func TestGenericTrace(t *testing.T) {
	var act []string
	called := func(s string) {
		act = append(act, s)
	}
	for _, test := range []struct {
		name string
		a    GenericTrace[int]
		b    GenericTrace[int]
		exp  []string
	}{
		{
			name: "from a",
			a: GenericTrace[int]{
				OnValue: func(v int) func(int) {
					called("a:value")
					return func(v int) { called("a:done") }
				},
				OnPair: func(prev, next int) { called("a:pair") },
				OnPtr:  func(e *GenericEvent[int]) { called("a:ptr:" + e.Kind) },
			},
			exp: []string{"a:value", "a:done", "a:pair", "a:ptr:k"},
		},
		{
			name: "from both",
			a: GenericTrace[int]{
				OnValue: func(v int) func(int) {
					called("a:value")
					return func(v int) { called("a:done") }
				},
			},
			b: GenericTrace[int]{
				OnValue: func(v int) func(int) {
					called("b:value")
					return func(v int) { called("b:done") }
				},
				OnPair: func(prev, next int) { called("b:pair") },
			},
			exp: []string{"a:value", "b:value", "a:done", "b:done", "b:pair"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Cleanup(func() { act = nil })
			ctx := WithGenericTrace(context.Background(), test.a)
			ctx = WithGenericTrace(ctx, test.b)
			trace := ContextGenericTrace[int](ctx)
			trace.onValue(context.Background(), 1)(2)
			genericTraceOnPair(context.Background(), trace, 1, 2)
			trace.onPtr(context.Background(), &GenericEvent[int]{Kind: "k"})
			if exp := test.exp; !reflect.DeepEqual(act, exp) {
				t.Fatalf("unexpected calls: %v; want %v", act, exp)
			}
		})
	}
}

func TestGenericComposeField(t *testing.T) {
	var act []string
	called := func(s string) {
		act = append(act, s)
	}
	a := GenericOuterTrace{
		Inner: GenericTrace[int]{
			OnPair: func(prev, next int) { called("a:inner") },
		},
		OnOuter: func() { called("a:outer") },
	}
	b := GenericOuterTrace{
		Inner: GenericTrace[int]{
			OnPair: func(prev, next int) { called("b:inner") },
		},
	}
	c := a.Compose(b)
	c.Inner.onPair(context.Background(), 1, 2)
	c.onOuter()
	if exp := []string{"a:inner", "b:inner", "a:outer"}; !reflect.DeepEqual(act, exp) {
		t.Fatalf("unexpected calls: %v; want %v", act, exp)
	}
}

func TestGenericBuildTagTrace(t *testing.T) {
	t0 := GenericBuildTagTrace[string]{
		OnValue: func(string) func(string) {
			panic("must not be called")
		},
		OnPair: func(prev, next string) {
			panic("must not be called")
		},
	}
	trace := t0.Compose(GenericBuildTagTrace[string]{})
	trace.onValue(context.Background(), "a")("b")
	trace.onPair(context.Background(), "a", "b")
	genericBuildTagTraceOnValue(context.Background(), trace, "a")("b")
}

func BenchmarkBuildTagTrace(b *testing.B) {
	x := BuildTagTrace{
		OnSomethingA: func() func() {
			return func() {
				//
			}
		},
		OnSomethingB: func(int8, int16) func(int32, int64) {
			return func(int32, int64) {
				//
			}
		},
		OnSomethingC: func(Type) func(Type) {
			return func(Type) {
				//
			}
		},
	}

	t := x.Compose(x).Compose(x).Compose(x)

	b.Run("OnSomethingA", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			t.onSomethingA(context.Background())()
		}
	})
	b.Run("OnSomethingB", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			t.onSomethingB(context.Background(), 1, 2)(3, 4)
		}
	})
	b.Run("OnSomethingC", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			t.onSomethingC(context.Background(), Type{})(Type{})
		}
	})
}
