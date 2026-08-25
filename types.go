package metrictree

import "time"

type AggKind string

const (
    AggSum   AggKind = "sum"
    AggAvg   AggKind = "avg"
    AggMax   AggKind = "max"
    AggMin   AggKind = "min"
    AggCount AggKind = "count"
)

type Metric struct {
    Name  string
    Value float64
    Kind  AggKind
}

type Node struct {
    Path      string
    Parent    string
    Local     map[string]float64
    RolledUp  map[string]float64
    Created   time.Time
    Updated   time.Time
    ChildCount int
}

type SubtreeResult struct {
    Root   string
    Nodes  []Node
    Totals map[string]float64
}

type Stats struct {
    NodesTotal   int
    MetricsTotal int
    RollUpCount  int64
    QueryCount   int64
}

type Health struct {
    OK     bool
    Closed bool
    NodeID string
}
