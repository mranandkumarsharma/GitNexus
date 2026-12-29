package store

type Reader interface{ Get(key string) string }

type Writer interface {
	Put(key, value string) string
}

// Closer has the same name as an interface of package main.
type Closer interface{ Close() string }

type ReadWriter interface {
	Reader
	Writer
}

type Flusher interface {
	Flush() string
	Close() string
}

type Memory struct{ Name string }

func (m *Memory) Get(key string) string        { return m.Name + ".Get" }
func (m *Memory) Put(key, value string) string { return m.Name + ".Put" }
func (m *Memory) Close() string                { return m.Name + ".Close" }
func (m *Memory) Flush() string                { return m.Name + ".Flush" }

type Deep struct{ Memory }
