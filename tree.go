package metrictree

import (
	"sync"

	"github.com/LYH2263/go-metrictree/internal/aggregate"
	"github.com/LYH2263/go-metrictree/internal/audit"
	"github.com/LYH2263/go-metrictree/internal/nodestore"
)

type Tree struct {
	opts              Options
	store             *nodestore.Store
	audit             *audit.Logger
	mu                sync.RWMutex
	closed            bool
	subtreeNodesCache []Node
	subtreeNodesRoot  string
	rollUps           int64
	queries           int64
	aggKinds          map[string]aggregate.Kind
}

func New(opts Options) (*Tree, error) {
	o := opts.withDefaults()
	t := &Tree{
		opts:     o,
		store:    nodestore.New(o.MaxNodes),
		aggKinds: defaultAggKinds(),
	}
	if o.AuditPath != "" {
		lg, err := audit.Open(o.AuditPath)
		if err != nil {
			return nil, err
		}
		t.audit = lg
	}
	root := Node{
		Path:   o.RootPath,
		Parent: "",
		Local:  map[string]float64{},
	}
	if err := t.store.Put(nodeToStore(root)); err != nil {
		return nil, mapStoreErr(err)
	}
	return t, nil
}

func defaultAggKinds() map[string]aggregate.Kind {
	return map[string]aggregate.Kind{
		"requests":   aggregate.KindSum,
		"latency_ms": aggregate.KindAvg,
		"errors":     aggregate.KindSum,
		"cpu":        aggregate.KindMax,
	}
}

func (t *Tree) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	if t.audit != nil {
		return t.audit.Close()
	}
	return nil
}

func (t *Tree) checkOpen() error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return ErrClosed
	}
	return nil
}
