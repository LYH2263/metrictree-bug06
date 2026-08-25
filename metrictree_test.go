package metrictree_test

import (
	"testing"

	mt "github.com/LYH2263/go-metrictree"
)

func newTree(t *testing.T) *mt.Tree {
	t.Helper()
	tr, err := mt.New(mt.Options{MaxNodes: 64})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tr.Close() })
	return tr
}
