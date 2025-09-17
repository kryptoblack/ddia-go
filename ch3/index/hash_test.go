package index_test

import (
	"testing"

	"github.com/kryptoblack/ddia-go/ch3/index"
)

func TestHas(t *testing.T) {
	t.Run("Cache Miss", func(t *testing.T) {
		h := index.NewHashIndex()
		expected := false
		key := "A"
		actual, err := h.Has(key)
		if err != nil {
			t.Error(err.Error())
		}

		if actual != expected {
			t.Errorf("Expected value for key %s is %v, but received %v", key, expected, actual)
		}
	})

	t.Run("Cache Hit", func(t *testing.T) {
		h := index.NewHashIndex()
		expected := true
		key := "A"
		if err := h.Set(key, 0); err != nil {
			t.Error(err)
		}

		actual, err := h.Has(key)
		if err != nil {
			t.Error(err.Error())
		}

		if actual != expected {
			t.Errorf("Expected value for key %s is %v, but received %v", key, expected, actual)
		}
	})
}

func TestGet(t *testing.T) {
	t.Run("Cache Miss", func(t *testing.T) {
		h := index.NewHashIndex()
		key := "A"
		if _, err := h.Get(key); err == nil {
			t.Error("Expected error however got nil")
		}
	})

	t.Run("Cache Hit", func(t *testing.T) {
		h := index.NewHashIndex()
		expected := 0
		key := "A"
		if err := h.Set(key, expected); err != nil {
			t.Error(err)
		}

		actual, err := h.Get(key)
		if err != nil {
			t.Error(err.Error())
		}

		if actual != expected {
			t.Errorf("Expected value for key %s is %d, but received %d", key, expected, actual)
		}
	})
}

func TestSet(t *testing.T) {}
