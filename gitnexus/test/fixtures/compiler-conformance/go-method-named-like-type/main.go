package main

import kv "example.com/accessor/store"

func parameters(tx *kv.Tx, b kv.Bucket, log *kv.Log) string {
	return tx.Name() + b.Name() + log.Name()
}

func variables() string {
	var tx *kv.Tx
	b := kv.Bucket{}
	log := &kv.Log{}
	return tx.Name() + b.Name() + log.Name()
}

// The accessors keep their own result types.
func accessors(b *kv.Bucket, tx *kv.Tx) string {
	log, _ := tx.Bucket()
	return b.Tx().Name() + log.Name()
}

func main() {
	b := kv.Open()
	got := parameters(b.Tx(), *b, &kv.Log{}) + variables() + accessors(b, b.Tx())
	if got != "txbucketlogtxbucketlogtxlog" {
		panic(got)
	}
	if kv.Report() != "txbucketlogtxbucketlogtxbucketlog" {
		panic(kv.Report())
	}
}
