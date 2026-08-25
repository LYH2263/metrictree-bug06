package metrictree

import (
    "bytes"
    "context"
    "fmt"
    "sort"
    "strconv"

    ipath "github.com/LYH2263/go-metrictree/internal/path"
)

func (t *Tree) ExportCSV(ctx context.Context) ([]byte, error) {
    if err := ctx.Err(); err != nil {
        return nil, err
    }
    if err := t.checkOpen(); err != nil {
        return nil, err
    }
    nodes := nodesFromStore(t.store.List())
    sort.Slice(nodes, func(i, j int) bool {
        return nodes[i].Path < nodes[j].Path
    })
    var buf bytes.Buffer
    buf.WriteString("path,parent,metric,value,rolled_up\n")
    for _, n := range nodes {
        keys := metricKeys(n)
        for _, k := range keys {
            loc := n.Local[k]
            roll := n.RolledUp[k]
            line := fmt.Sprintf("%q,%q,%s,%s,%s\n",
                n.Path,
                n.Parent,
                csvEscape(k),
                formatFloat(loc),
                formatFloat(roll),
            )
            buf.WriteString(line)
        }
        if len(keys) == 0 {
            line := fmt.Sprintf("%q,%q,,,\n", n.Path, n.Parent)
            buf.WriteString(line)
        }
    }
    if t.audit != nil {
        t.audit.Printf("export csv nodes=%d bytes=%d", len(nodes), buf.Len())
    }
    return buf.Bytes(), nil
}

func (t *Tree) ExportSubtreeCSV(ctx context.Context, root string) ([]byte, error) {
    if err := ctx.Err(); err != nil {
        return nil, err
    }
    res, err := t.QuerySubtree(ctx, ipath.Normalize(root))
    if err != nil {
        return nil, err
    }
    var buf bytes.Buffer
    buf.WriteString("path,parent,metric,value\n")
    sort.Slice(res.Nodes, func(i, j int) bool {
        return res.Nodes[i].Path < res.Nodes[j].Path
    })
    for _, n := range res.Nodes {
        keys := metricKeys(n)
        for _, k := range keys {
            line := fmt.Sprintf("%q,%q,%s,%s\n",
                n.Path, n.Parent, csvEscape(k), formatFloat(n.Local[k]))
            buf.WriteString(line)
        }
    }
    buf.WriteString("# totals\n")
    tkeys := sortedKeys(res.Totals)
    for _, k := range tkeys {
        buf.WriteString(fmt.Sprintf(",,%s,%s\n", csvEscape(k), formatFloat(res.Totals[k])))
    }
    return buf.Bytes(), nil
}

func metricKeys(n Node) []string {
    seen := make(map[string]struct{})
    for k := range n.Local {
        seen[k] = struct{}{}
    }
    for k := range n.RolledUp {
        seen[k] = struct{}{}
    }
    keys := make([]string, 0, len(seen))
    for k := range seen {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    return keys
}

func sortedKeys(m map[string]float64) []string {
    keys := make([]string, 0, len(m))
    for k := range m {
        keys = append(keys, k)
    }
    sort.Strings(keys)
    return keys
}

func csvEscape(s string) string {
    if s == "" {
        return ""
    }
    return strconv.Quote(s)
}

func formatFloat(v float64) string {
    return strconv.FormatFloat(v, 'f', -1, 64)
}
