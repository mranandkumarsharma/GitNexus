package main

import (
	"os"

	"example.com/results/pool"
	"example.com/results/store"
)

type Local struct{}

func (l *Local) Close() string { return "local" }

// Open shares its name with os.Open and pool.Open.
func Open(name string) (*Local, error) { return &Local{}, nil }

func slots() string {
	r, w := store.Pair()
	_, second := store.Pair()
	named, last := store.Named()
	return r.Close() + w.Close() + second.Close() + named.Close() + last.Close()
}

func moreSlots() string {
	first, second, err := store.Grouped()
	_, w := store.Last()
	if err != nil {
		return err.Error()
	}
	return first.Close() + second.Close() + w.Close()
}

func single() string {
	w := store.Single()
	return w.Close()
}

func methods(s *store.Store, p *pool.Pool) string {
	w, r := s.Pair()
	pooled, _ := p.Pair()
	return w.Close() + r.Close() + pooled.Close()
}

func reused(c store.Closer) string {
	c, w := store.Pair()
	var r *store.Reader
	r, other := store.Pair()
	return c.Close() + w.Close() + r.Close() + other.Close()
}

func headers() string {
	text := ""
	if r, w := store.Pair(); r != nil {
		text += w.Close()
	}
	for w := range []int{1} {
		_ = w
		r, w := store.Pair()
		text += r.Close() + w.Close()
	}
	return text
}

func open() string {
	file, err := os.Open(os.DevNull)
	if err != nil {
		return err.Error()
	}
	defer file.Close()
	local, _ := Open("local")
	pooled, _ := pool.Open("pool")
	return local.Close() + pooled.Close()
}

// The element types belong to another package than the functions.
func elements() string {
	text := ""
	writers, err := pool.List()
	if err != nil {
		return err.Error()
	}
	for _, w := range writers {
		text += w.Close()
	}
	byName, _ := pool.Index()
	for _, w := range byName {
		text += w.Close()
	}
	_, readers := pool.Values()
	for _, r := range readers {
		text += r.Close()
	}
	return text + writers[0].Close() + byName["a"].Close()
}

func main() {
	got := []string{
		slots(), moreSlots(), single(),
		methods(&store.Store{}, &pool.Pool{}), reused(nil), headers(), open(), elements(),
	}
	want := []string{
		"readerwriterwriterreaderwriter", "writerwriterwriter", "writer",
		"writerreaderreader", "readerwriterreaderwriter", "writerreaderwriter", "localpool", "writerwriterreaderwriterwriter",
	}
	for i, text := range want {
		if got[i] != text {
			panic(got[i] + " is not " + text)
		}
	}
}
