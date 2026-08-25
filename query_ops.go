package metrictree

import (
	"context"

	"github.com/LYH2263/go-metrictree/internal/aggregate"
	ipath "github.com/LYH2263/go-metrictree/internal/path"
	"github.com/LYH2263/go-metrictree/internal/rollup"
)

func (t *Tree) RollUp(ctx context.Context, path string) (map[string]float64, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := t.checkOpen(); err != nil {
		return nil, err
	}
	path = ipath.Normalize(path)
	if _, ok := t.store.Get(path); !ok {
		return nil, ErrNotFound
	}
	all := nodesFromStore(t.store.List())
	inputs := toRollupInputs(all)
	kinds := t.aggKinds
	var rolled map[string]float64
	for _, inp := range inputs {
		if inp.Path == path {
			res := rollup.RollUpNode(inp, kinds)
			rolled = res.Rolled
			break
		}
	}
	if rolled == nil {
		n, _ := t.store.Get(path)
		rolled = copyFloatMap(n.Local)
	}
	if err := t.store.SetRolledUp(path, rolled); err != nil {
		return nil, mapStoreErr(err)
	}
	t.mu.Lock()
	t.rollUps++
	t.mu.Unlock()
	if t.audit != nil {
		t.audit.Printf("rollup path=%s keys=%d", path, len(rolled))
	}
	return copyFloatMap(rolled), nil
}

func (t *Tree) QuerySubtree(ctx context.Context, root string) (SubtreeResult, error) {
	if err := ctx.Err(); err != nil {
		return SubtreeResult{}, err
	}
	if err := t.checkOpen(); err != nil {
		return SubtreeResult{}, err
	}
	root = ipath.Normalize(root)
	if !t.store.HasPrefix(root) {
		return SubtreeResult{}, ErrNotFound
	}
	var nodes []Node
	if t.subtreeNodesCache != nil && t.subtreeNodesRoot == root {
		nodes = t.subtreeNodesCache
	} else {
		nodes = nodesFromStore(t.store.Subtree(root))
		t.subtreeNodesCache = nodes
		t.subtreeNodesRoot = root
	}
	inputs := make([]rollup.NodeInput, len(nodes))
	for i, n := range nodes {
		inputs[i] = rollup.NodeInput{
			Path:   n.Path,
			Parent: n.Parent,
			Local:  copyFloatMap(n.Local),
		}
	}
	totals := rollup.TotalsForSubtree(inputs, root, t.aggKinds)
	t.mu.Lock()
	t.queries++
	t.mu.Unlock()
	if t.audit != nil {
		t.audit.Printf("query subtree=%s nodes=%d", root, len(nodes))
	}
	return SubtreeResult{
		Root:   root,
		// copyNodes decouples the returned slice from the internal
		// subtreeNodesCache: a caller mutating res.Nodes must not be able to
		// corrupt the cache (and thus subsequent QuerySubtree / Detach /
		// ExportSubtreeCSV results). The cache itself is left untouched.
		Nodes:  copyNodes(t.subtreeNodesCache),
		Totals: aggregate.CopyMap(totals),
	}, nil
}
