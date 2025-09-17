package index

type Index interface {
	Has(k string) (bool, error)
	Get(k string) (int, error)
	Set(k, v string) error
}
