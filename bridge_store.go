package metrictree

import (
    "errors"

    "github.com/LYH2263/go-metrictree/internal/nodestore"
    "github.com/LYH2263/go-metrictree/internal/rollup"
)

func nodeToStore(n Node) nodestore.Node {
    loc := make(map[string]float64, len(n.Local))
    for k, v := range n.Local {
        loc[k] = v
    }
    roll := make(map[string]float64, len(n.RolledUp))
    for k, v := range n.RolledUp {
        roll[k] = v
    }
    return nodestore.Node{
        Path:       n.Path,
        Parent:     n.Parent,
        Local:      loc,
        RolledUp:   roll,
        Created:    n.Created,
        Updated:    n.Updated,
        ChildCount: n.ChildCount,
    }
}

func nodeFromStore(n nodestore.Node) Node {
    loc := make(map[string]float64, len(n.Local))
    for k, v := range n.Local {
        loc[k] = v
    }
    roll := make(map[string]float64, len(n.RolledUp))
    for k, v := range n.RolledUp {
        roll[k] = v
    }
    return Node{
        Path:       n.Path,
        Parent:     n.Parent,
        Local:      loc,
        RolledUp:   roll,
        Created:    n.Created,
        Updated:    n.Updated,
        ChildCount: n.ChildCount,
    }
}

func nodesFromStore(list []nodestore.Node) []Node {
    out := make([]Node, len(list))
    for i, n := range list {
        out[i] = nodeFromStore(n)
    }
    return out
}

// copyNodes returns a slice that shares no backing array or map with the
// input, so callers can mutate the result without affecting any internal
// cache that the source came from.
func copyNodes(in []Node) []Node {
    if in == nil {
        return nil
    }
    out := make([]Node, len(in))
    for i, n := range in {
        out[i] = Node{
            Path:       n.Path,
            Parent:     n.Parent,
            Local:      copyFloatMap(n.Local),
            RolledUp:   copyFloatMap(n.RolledUp),
            Created:    n.Created,
            Updated:    n.Updated,
            ChildCount: n.ChildCount,
        }
    }
    return out
}

func toRollupInputs(nodes []Node) []rollup.NodeInput {
    byParent := make(map[string][]Node)
    for _, n := range nodes {
        byParent[n.Parent] = append(byParent[n.Parent], n)
    }
    var build func(Node) rollup.NodeInput
    build = func(n Node) rollup.NodeInput {
        inp := rollup.NodeInput{
            Path:   n.Path,
            Parent: n.Parent,
            Local:  copyFloatMap(n.Local),
        }
        for _, c := range byParent[n.Path] {
            inp.Children = append(inp.Children, build(c))
        }
        return inp
    }
    var roots []rollup.NodeInput
    for _, n := range nodes {
        if n.Parent == "" || !hasNode(nodes, n.Parent) {
            roots = append(roots, build(n))
        }
    }
    if len(roots) == 1 {
        return roots
    }
    out := make([]rollup.NodeInput, 0, len(nodes))
    for _, n := range nodes {
        out = append(out, rollup.NodeInput{
            Path:   n.Path,
            Parent: n.Parent,
            Local:  copyFloatMap(n.Local),
        })
    }
    return out
}

func hasNode(nodes []Node, path string) bool {
    for _, n := range nodes {
        if n.Path == path {
            return true
        }
    }
    return false
}

func copyFloatMap(m map[string]float64) map[string]float64 {
    if m == nil {
        return map[string]float64{}
    }
    out := make(map[string]float64, len(m))
    for k, v := range m {
        out[k] = v
    }
    return out
}

func mapStoreErr(err error) error {
    if err == nil {
        return nil
    }
    switch {
    case errors.Is(err, nodestore.ErrDuplicate):
        return ErrDuplicate
    case errors.Is(err, nodestore.ErrNotFound):
        return ErrNotFound
    case errors.Is(err, nodestore.ErrFull):
        return ErrBadInput
    case errors.Is(err, nodestore.ErrHasKids):
        return ErrHasChildren
    default:
        return err
    }
}
