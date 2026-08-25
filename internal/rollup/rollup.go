package rollup

import (
    "github.com/LYH2263/go-metrictree/internal/aggregate"
)

type NodeInput struct {
    Path     string
    Parent   string
    Local    map[string]float64
    Children []NodeInput
}

type Result struct {
    Rolled map[string]float64
}

// RollUpNode aggregates local metrics with all descendant rolled values.
func RollUpNode(n NodeInput, kinds map[string]aggregate.Kind) Result {
    rolled := aggregate.CopyMap(n.Local)
    for _, c := range n.Children {
        childRes := RollUpNode(c, kinds)
        for k, v := range childRes.Rolled {
            kind := kinds[k]
            if kind == "" {
                kind = aggregate.KindSum
            }
            rolled[k] = aggregate.Reduce(kind, rolled[k], v)
        }
    }
    return Result{Rolled: rolled}
}

func RollUpForest(roots []NodeInput, kinds map[string]aggregate.Kind) map[string]map[string]float64 {
    out := make(map[string]map[string]float64)
    var walk func(NodeInput)
    walk = func(n NodeInput) {
        res := RollUpNode(n, kinds)
        out[n.Path] = res.Rolled
        for _, c := range n.Children {
            walk(c)
        }
    }
    for _, r := range roots {
        walk(r)
    }
    return out
}

func TotalsForSubtree(nodes []NodeInput, root string, kinds map[string]aggregate.Kind) map[string]float64 {
    forest := buildForest(nodes)
    for _, r := range forest {
        if r.Path == root || hasPrefix(root, r.Path) {
            return RollUpNode(r, kinds).Rolled
        }
    }
    return map[string]float64{}
}

func buildForest(nodes []NodeInput) []NodeInput {
    byPath := make(map[string]*NodeInput, len(nodes))
    for i := range nodes {
        cp := nodes[i]
        cp.Children = nil
        byPath[cp.Path] = &cp
    }
    var roots []NodeInput
    for _, n := range byPath {
        if n.Parent == "" {
            roots = append(roots, *n)
            continue
        }
        if p, ok := byPath[n.Parent]; ok {
            p.Children = append(p.Children, *n)
        } else {
            roots = append(roots, *n)
        }
    }
    return roots
}

func hasPrefix(root, path string) bool {
    if root == path {
        return true
    }
    if len(path) <= len(root) {
        return false
    }
    if path[len(root)] != '/' {
        return false
    }
    return true
}
