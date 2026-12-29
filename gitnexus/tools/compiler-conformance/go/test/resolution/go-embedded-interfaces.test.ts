import { describe, expect, getRelationships, it, useFixture } from '../../../support/fixtures.js';

const store = `package store

type Reader interface{ Get(key string) string }
type Writer interface{ Put(key string) string }
type ReadWriter interface {
	Reader
	Writer
}
type Sealed interface{ seal() }

type Memory struct{}

func (m *Memory) Get(key string) string { return key }
func (m *Memory) Put(key string) string { return key }
`;

const main = `package main

import "example.com/app/store"

// Logged replaces one method of the store it wraps.
type Logged struct{ store.ReadWriter }

func (l Logged) Get(key string) string { return l.ReadWriter.Get(key) }

type Wrapper struct{ *store.Memory }

// ReadWriter has Get at its own depth. The one of Memory is a level further down.
type Mixed struct {
	*Wrapper
	store.ReadWriter
}

func service(rw store.ReadWriter) string { return rw.Put("a") }
func replaced(l Logged) string           { return l.Get("a") }
func promoted(l *Logged) string          { return l.Put("a") }
func nearest(m Mixed) string             { return m.Get("a") }

func main() {
	m := &store.Memory{}
	println(service(m), replaced(Logged{m}), promoted(&Logged{m}), nearest(Mixed{&Wrapper{m}, m}))
}
`;

const rejected = `package rejected

import "example.com/app/store"

type A interface{ Close() }
type B interface{ Close() }
type Both struct {
	A
	B
}
type Hidden interface{ store.Sealed }
type Left interface{ Right }
type Right interface{ Left }

func ambiguous(b Both) { b.Close() }
func hidden(h Hidden)  { h.seal() }
func cyclic(l Left)    { l.Close() }
`;

describe('Go methods from embedded interfaces', () => {
  const graph = useFixture(
    'go-embedded-interfaces',
    {
      'go.mod': 'module example.com/app\n\ngo 1.21\n',
      'store/store.go': store,
      'main.go': main,
      'rejected/rejected.go': rejected,
    },
    { skipGraphPhases: true },
  );
  const targets = (caller: string, dispatched: boolean) =>
    getRelationships(graph(), 'CALLS')
      .filter((edge) => edge.source === caller)
      .filter((edge) => (edge.rel.reason === 'interface-dispatch') === dispatched)
      .map((edge) => edge.rel.targetId);

  it.each([
    ['service', 'Method:store/store.go:Writer.Put#1'],
    ['replaced', 'Method:main.go:Logged.Get#1'],
    ['promoted', 'Method:store/store.go:Writer.Put#1'],
    ['nearest', 'Method:store/store.go:Reader.Get#1'],
  ])('selects the declaration that supplies the method in %s', (caller, target) => {
    expect(targets(caller, false)).toEqual([target]);
  });

  it('reaches the implementation behind an embedded interface', () => {
    expect(targets('service', true)).toEqual(['Method:store/store.go:Memory.Put#1']);
  });

  it.each(['ambiguous', 'hidden', 'cyclic'])('selects nothing in %s', (caller) => {
    expect([...targets(caller, false), ...targets(caller, true)]).toEqual([]);
  });
});
