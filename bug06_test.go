package metrictree_test

import (
	"context"
	"testing"
)

func TestBug06_QuerySubtreeNodesIsolate(t *testing.T) {
	tr := newTree(t)
	ctx := context.Background()
	if err := tr.Attach(ctx, "/svc/a", "/", map[string]float64{"requests": 10}); err != nil {
		t.Fatal(err)
	}
	res, err := tr.QuerySubtree(ctx, "/")
	if err != nil {
		t.Fatal(err)
	}
	for i := range res.Nodes {
		if res.Nodes[i].Path == "/svc/a" {
			res.Nodes[i].Path = "/mutated"
			break
		}
	}
	res2, err := tr.QuerySubtree(ctx, "/")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range res2.Nodes {
		if n.Path == "/mutated" {
			t.Fatal("nodes alias")
		}
	}
}
