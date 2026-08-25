package metrictree

func (t *Tree) Health() Health {
    t.mu.RLock()
    defer t.mu.RUnlock()
    return Health{OK: !t.closed, Closed: t.closed, NodeID: t.opts.NodeID}
}

func (t *Tree) Stats() Stats {
    return Stats{
        NodesTotal:   t.store.Len(),
        MetricsTotal: t.store.MetricCount(),
        RollUpCount:  t.rollUps,
        QueryCount:   t.queries,
    }
}
