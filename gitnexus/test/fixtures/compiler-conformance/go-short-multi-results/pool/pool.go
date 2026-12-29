package pool

import "example.com/results/store"

type Pool struct{}

func (p *Pool) Close() string { return "pool" }

func (p *Pool) Pair() (*store.Reader, error) { return &store.Reader{}, nil }

func Open(name string) (*Pool, error) { return &Pool{}, nil }

func List() ([]*store.Writer, error) { return []*store.Writer{{}}, nil }

func Index() (byName map[string]*store.Writer, err error) {
	return map[string]*store.Writer{"a": {}}, nil
}

func Values() (int, []store.Reader) { return 1, []store.Reader{{}} }
