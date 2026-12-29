package store

func Report() string {
	tx := &Tx{}
	b := Open()
	log := new(Log)
	return sameFile(tx, b) + sameFileValues() + tx.Name() + b.Name() + log.Name()
}
