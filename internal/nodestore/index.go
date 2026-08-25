package nodestore

import "sort"

type Index struct {
    byParent map[string][]string
}

func BuildIndex(nodes []Node) *Index {
    idx := &Index{byParent: make(map[string][]string)}
    for _, n := range nodes {
        idx.byParent[n.Parent] = append(idx.byParent[n.Parent], n.Path)
    }
    for k := range idx.byParent {
        sort.Strings(idx.byParent[k])
    }
    return idx
}

func (i *Index) Children(parent string) []string {
    return append([]string(nil), i.byParent[parent]...)
}

func (i *Index) DepthFirst(root string, known map[string]Node) []Node {
    var out []Node
    var walk func(string)
    walk = func(p string) {
        if n, ok := known[p]; ok {
            out = append(out, n)
        }
        for _, c := range i.byParent[p] {
            walk(c)
        }
    }
    walk(root)
    return out
}

func (i *Index) Ancestors(path string) []string {
    parts := splitPath(path)
    if len(parts) == 0 {
        return nil
    }
    var anc []string
    cur := ""
    for _, p := range parts[:len(parts)-1] {
        if cur == "" {
            cur = p
        } else {
            cur = cur + "/" + p
        }
        anc = append(anc, cur)
    }
    return anc
}

func splitPath(path string) []string {
    if path == "" || path == "/" {
        return nil
    }
    path = trimSlash(path)
    if path == "" {
        return nil
    }
    var parts []string
    start := 0
    for i := 0; i < len(path); i++ {
        if path[i] == '/' {
            if i > start {
                parts = append(parts, path[start:i])
            }
            start = i + 1
        }
    }
    if start < len(path) {
        parts = append(parts, path[start:])
    }
    return parts
}

func trimSlash(s string) string {
    for len(s) > 0 && s[0] == '/' {
        s = s[1:]
    }
    for len(s) > 0 && s[len(s)-1] == '/' {
        s = s[:len(s)-1]
    }
    return s
}
