package pool

import "example.com/results/store"

type Pool struct{}

func (p *Pool) Close() string { return "pool" }

func (p *Pool) Pair() (*store.Reader, error) { return &store.Reader{}, nil }

func Open(name string) (*Pool, error) { return &Pool{}, nil }
