package main

import "example.com/embedded/store"

type Closer interface{ Close() string }

// Local embeds an interface of this package, Remote one of another package.
type Local interface {
	Closer
	Get(key string) string
}

type Remote interface {
	store.Closer
	Get(key string) string
}

type Session interface {
	store.ReadWriter
	Closer
}

type Outer interface{ Session }

// Same method from two interfaces: the first one in the list supplies it.
type FlusherFirst interface {
	store.Flusher
	Closer
}

type CloserFirst interface {
	Closer
	store.Flusher
}

// The first interface gets Close from one level further down.
type Nested interface {
	Local
	store.Closer
}

// An own method comes before an embedded one.
type Own interface {
	store.Closer
	Close() string
}

type Pool struct {
	*store.Deep
	Outer Outer
}

func local(l Local) string               { return l.Close() + l.Get("a") }
func remote(r Remote) string             { return r.Close() + r.Get("a") }
func session(s Session) string           { return s.Get("a") + s.Put("a", "b") + s.Close() }
func outer(o Outer) string               { return o.Get("a") + o.Close() }
func flusherFirst(f FlusherFirst) string { return f.Close() + f.Flush() }
func closerFirst(c CloserFirst) string   { return c.Close() + c.Flush() }
func nested(n Nested) string             { return n.Close() + n.Get("a") }
func own(o Own) string                   { return o.Close() }
func pool(p Pool) string                 { return p.Close() + p.Outer.Put("a", "b") }

func variables(s Session) string {
	put := s.Put
	list := []Session{s}
	byName := map[string]Outer{"a": s}
	out := put("a", "b")
	for _, item := range list {
		out += item.Close()
	}
	return out + list[0].Get("a") + byName["a"].Close()
}

func main() {
	m := &store.Memory{Name: "m"}
	got := local(m) + remote(m) + session(m) + outer(m) + flusherFirst(m) + closerFirst(m) + nested(m) + own(m)
	got += pool(Pool{&store.Deep{Memory: *m}, m}) + variables(m)
	if got == "" {
		panic("no method ran")
	}
}
