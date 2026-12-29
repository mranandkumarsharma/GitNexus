package store

type Tx struct{ open bool }

func (t *Tx) Name() string { return "tx" }

type Log struct{ size int }

func (l *Log) Name() string { return "log" }

type Bucket struct {
	tx  *Tx
	log *Log
}

func (b *Bucket) Name() string { return "bucket" }

// An accessor often has the name of the type it returns.
func (b *Bucket) Tx() *Tx { return b.tx }

// A method can also have the name of a type it does not return.
func (t *Tx) Bucket() (*Log, error) { return &Log{}, nil }

func (t *Tx) Log() int { return 0 }

func Open() *Bucket { return &Bucket{tx: &Tx{}, log: &Log{}} }

func sameFile(tx *Tx, b *Bucket) string {
	var log *Log
	return tx.Name() + b.Name() + log.Name()
}

func sameFileValues() string {
	tx := &Tx{}
	b := Bucket{}
	log := new(Log)
	return tx.Name() + b.Name() + log.Name()
}
