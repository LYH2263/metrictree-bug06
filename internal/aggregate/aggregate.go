package aggregate

type Kind string

const (
    KindSum   Kind = "sum"
    KindAvg   Kind = "avg"
    KindMax   Kind = "max"
    KindMin   Kind = "min"
    KindCount Kind = "count"
)

func Reduce(kind Kind, a, b float64) float64 {
    switch kind {
    case KindMax:
        if b > a {
            return b
        }
        return a
    case KindMin:
        if a == 0 {
            return b
        }
        if b < a {
            return b
        }
        return a
    case KindAvg:
        return (a + b) / 2
    case KindCount:
        return a + 1
    default:
        return a + b
    }
}

func Aggregate(values []float64, kind Kind) float64 {
    if len(values) == 0 {
        return 0
    }
    switch kind {
    case KindMax:
        m := values[0]
        for _, v := range values[1:] {
            if v > m {
                m = v
            }
        }
        return m
    case KindMin:
        m := values[0]
        for _, v := range values[1:] {
            if v < m {
                m = v
            }
        }
        return m
    case KindAvg:
        var s float64
        for _, v := range values {
            s += v
        }
        return s / float64(len(values))
    case KindCount:
        return float64(len(values))
    default:
        var s float64
        for _, v := range values {
            s += v
        }
        return s
    }
}

func CopyMap(src map[string]float64) map[string]float64 {
    if src == nil {
        return map[string]float64{}
    }
    out := make(map[string]float64, len(src))
    for k, v := range src {
        out[k] = v
    }
    return out
}

func MergeMaps(a, b map[string]float64, kinds map[string]Kind) map[string]float64 {
    out := CopyMap(a)
    for k, v := range b {
        kind := kinds[k]
        if kind == "" {
            kind = KindSum
        }
        out[k] = Reduce(kind, out[k], v)
    }
    return out
}
