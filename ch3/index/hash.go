package index

import (
	"fmt"
)

type Hash struct {
	store map[string]int
}

func NewHashIndex() *Hash {
	return &Hash{
		store: make(map[string]int),
	}
}

func (h *Hash) Has(k string) (bool, error) {
	if h.store == nil {
		return false, fmt.Errorf("store not defined")
	}

	if _, ok := h.store[k]; !ok {
		return false, nil
	}

	return true, nil
}

func (h *Hash) Get(k string) (int, error) {
	if h.store == nil {
		return 0, fmt.Errorf("store not defined")
	}

	if v, ok := h.store[k]; ok {
		return v, nil
	}

	return 0, fmt.Errorf("Key %s not found", k)
}

func (h *Hash) Set(k string, v int) error {
	if h.store == nil {
		return fmt.Errorf("store not defined")
	}

	h.store[k] = v
	return nil
}
