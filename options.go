package metrictree

type Options struct {
    NodeID    string
    MaxNodes  int
    AuditPath string
    RootPath  string
}

func (o Options) withDefaults() Options {
    if o.NodeID == "" {
        o.NodeID = "local"
    }
    if o.MaxNodes <= 0 {
        o.MaxNodes = 4096
    }
    if o.RootPath == "" {
        o.RootPath = "/"
    }
    return o
}
