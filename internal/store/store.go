package store

type KVStore interface {
	Get(string) any
	Set(string, any) error
	Delete(string) any
	Size() int
}
