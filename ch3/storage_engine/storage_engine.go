package storageengine

type StorageEngine interface {
	Get(k string) (string, error)
	Set(k, v string) error
}
