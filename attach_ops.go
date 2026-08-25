package metrictree

import (
    "context"
    "time"

    ipath "github.com/LYH2263/go-metrictree/internal/path"
    "github.com/LYH2263/go-metrictree/internal/validate"
)

func (t *Tree) Attach(ctx context.Context, path string, parent string, local map[string]float64) error {
    if err := ctx.Err(); err != nil {
        return err
    }
    if err := t.checkOpen(); err != nil {
        return err
    }
    path = ipath.Normalize(path)
    if parent != "" {
        parent = ipath.Normalize(parent)
    }
    if err := validate.Attach(parent, path); err != nil {
        return ErrBadInput
    }
    if parent != "" {
        if _, ok := t.store.Get(parent); !ok {
            return ErrNotFound
        }
    }
    if ipath.IsChild(path, parent) {
        return ErrCycle
    }
    if local == nil {
        local = map[string]float64{}
    }
    for k, v := range local {
        if err := validate.MetricName(k); err != nil {
            return ErrBadInput
        }
        if err := validate.MetricValue(v); err != nil {
            return ErrBadInput
        }
    }
    n := Node{
        Path:   path,
        Parent: parent,
        Local:  copyFloatMap(local),
        Created: time.Now(),
    }
    if err := mapStoreErr(t.store.Put(nodeToStore(n))); err != nil {
        return err
    }
    if t.audit != nil {
        t.audit.Printf("attach path=%s parent=%s metrics=%d", path, parent, len(local))
    }
    return nil
}

func (t *Tree) Detach(ctx context.Context, path string) error {
    if err := ctx.Err(); err != nil {
        return err
    }
    if err := t.checkOpen(); err != nil {
        return err
    }
    path = ipath.Normalize(path)
    if path == t.opts.RootPath {
        return ErrBadInput
    }
    if err := mapStoreErr(t.store.Delete(path)); err != nil {
        return err
    }
    if t.audit != nil {
        t.audit.Printf("detach path=%s", path)
    }
    return nil
}

func (t *Tree) ListNodes() []Node {
    return nodesFromStore(t.store.List())
}
