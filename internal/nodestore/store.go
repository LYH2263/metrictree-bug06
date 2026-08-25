package nodestore

import (
    "errors"
    "sync"
    "time"
)

var (
    ErrDuplicate = errors.New("nodestore: duplicate path")
    ErrNotFound  = errors.New("nodestore: not found")
    ErrFull      = errors.New("nodestore: store full")
    ErrHasKids   = errors.New("nodestore: has children")
)

type Node struct {
    Path       string
    Parent     string
    Local      map[string]float64
    RolledUp   map[string]float64
    Created    time.Time
    Updated    time.Time
    ChildCount int
}

type Store struct {
    mu     sync.RWMutex
    nodes  map[string]*Node
    max    int
    metric int
}

func New(max int) *Store {
    return &Store{
        nodes: make(map[string]*Node),
        max:   max,
    }
}

func (s *Store) Put(n Node) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    if _, dup := s.nodes[n.Path]; dup {
        return ErrDuplicate
    }
    if len(s.nodes) >= s.max {
        return ErrFull
    }
    if n.Local == nil {
        n.Local = map[string]float64{}
    }
    if n.RolledUp == nil {
        n.RolledUp = map[string]float64{}
    }
    if n.Created.IsZero() {
        n.Created = time.Now()
    }
    n.Updated = n.Created
    cp := n
    s.nodes[n.Path] = &cp
    s.metric += len(n.Local)
    if n.Parent != "" {
        if p, ok := s.nodes[n.Parent]; ok {
            p.ChildCount++
            p.Updated = time.Now()
        }
    }
    return nil
}

func (s *Store) Get(path string) (Node, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    n, ok := s.nodes[path]
    if !ok {
        return Node{}, false
    }
    return cloneNode(*n), true
}

func (s *Store) Delete(path string) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    n, ok := s.nodes[path]
    if !ok {
        return ErrNotFound
    }
    if n.ChildCount > 0 {
        return ErrHasKids
    }
    delete(s.nodes, path)
    s.metric -= len(n.Local)
    if s.metric < 0 {
        s.metric = 0
    }
    if n.Parent != "" {
        if p, ok := s.nodes[n.Parent]; ok {
            p.ChildCount--
            if p.ChildCount < 0 {
                p.ChildCount = 0
            }
            p.Updated = time.Now()
        }
    }
    return nil
}

func (s *Store) UpdateLocal(path string, local map[string]float64) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    n, ok := s.nodes[path]
    if !ok {
        return ErrNotFound
    }
    s.metric -= len(n.Local)
    vals := make(map[string]float64, len(local))
    for k, v := range local {
        vals[k] = v
    }
    n.Local = vals
    s.metric += len(vals)
    n.Updated = time.Now()
    return nil
}

func (s *Store) SetRolledUp(path string, rolled map[string]float64) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    n, ok := s.nodes[path]
    if !ok {
        return ErrNotFound
    }
    vals := make(map[string]float64, len(rolled))
    for k, v := range rolled {
        vals[k] = v
    }
    n.RolledUp = vals
    n.Updated = time.Now()
    return nil
}

func (s *Store) List() []Node {
    s.mu.RLock()
    defer s.mu.RUnlock()
    out := make([]Node, 0, len(s.nodes))
    for _, n := range s.nodes {
        out = append(out, cloneNode(*n))
    }
    return out
}

func (s *Store) Children(parent string) []Node {
    s.mu.RLock()
    defer s.mu.RUnlock()
    var out []Node
    for _, n := range s.nodes {
        if n.Parent == parent {
            out = append(out, cloneNode(*n))
        }
    }
    return out
}

func (s *Store) Len() int {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return len(s.nodes)
}

func (s *Store) MetricCount() int {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.metric
}

func (s *Store) HasPrefix(path string) bool {
    s.mu.RLock()
    defer s.mu.RUnlock()
    for p := range s.nodes {
        if p == path || hasPathPrefix(p, path) {
            return true
        }
    }
    return false
}

func (s *Store) Subtree(root string) []Node {
    s.mu.RLock()
    defer s.mu.RUnlock()
    var out []Node
    for p, n := range s.nodes {
        if p == root || hasPathPrefix(p, root) {
            out = append(out, cloneNode(*n))
        }
    }
    return out
}

func cloneNode(n Node) Node {
    loc := make(map[string]float64, len(n.Local))
    for k, v := range n.Local {
        loc[k] = v
    }
    roll := make(map[string]float64, len(n.RolledUp))
    for k, v := range n.RolledUp {
        roll[k] = v
    }
    n.Local = loc
    n.RolledUp = roll
    return n
}

func hasPathPrefix(path, prefix string) bool {
    if prefix == "" || prefix == "/" {
        return path != ""
    }
    if path == prefix {
        return true
    }
    if len(path) <= len(prefix) {
        return false
    }
    if path[len(prefix)] != '/' {
        return false
    }
    return len(path) > len(prefix) && path[:len(prefix)+1] == prefix+"/"
}
