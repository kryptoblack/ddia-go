package storageengine_test

import (
	"testing"

	"github.com/kryptoblack/ddia-go/ch3/storage_engine"
)

var l storageengine.LogStorageEngine

func init() {
	l = storageengine.LogStorageEngine{
		Filepath:  "/tmp/database.log",
		Separator: ',',
	}
}

func TestLogStorageEngineCreate(t *testing.T) {
	if len(l.Filepath) == 0 {
		t.Errorf("Empty filepath: %s", l.Filepath)
	}
}

func TestLogStorageEngineGet(t *testing.T) {
	l.Set("1", "Test-1")
	l.Set("2", "Test-2")
	l.Set("3", "Test-3")
	l.Set("4", "Test-4")

	ret, err := l.Get("2")
	if err != nil {
		t.Error(err)
	}

	if ret != "Test-2" {
		t.Errorf("Expected output %s, but got %s", "Test-2", ret)
	}
}

func TestLogStorageEngineSet(t *testing.T) {
	k := "4"
	v := "Test-4"
	l.Set(k, v)

	ret, err := l.Get(k)
	if err != nil {
		t.Error(err)
	}

	if ret != "Test-4" {
		t.Errorf("Expected output %s, but got %s", v, ret)
	}
}
