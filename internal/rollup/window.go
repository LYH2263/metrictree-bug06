package rollup

import "time"

type Window struct {
    Start time.Time
    End   time.Time
    Step  time.Duration
}

func (w Window) Valid() bool {
    return !w.Start.IsZero() && !w.End.IsZero() && w.End.After(w.Start)
}

type Bucket struct {
    Start time.Time
    End   time.Time
    Value float64
}

func BucketSeries(values []float64, w Window) []Bucket {
    if len(values) == 0 || !w.Valid() {
        return nil
    }
    n := int(w.End.Sub(w.Start)/w.Step) + 1
    if n <= 0 {
        n = len(values)
    }
    if n > len(values) {
        n = len(values)
    }
    out := make([]Bucket, n)
    for i := 0; i < n; i++ {
        start := w.Start.Add(time.Duration(i) * w.Step)
        out[i] = Bucket{
            Start: start,
            End:   start.Add(w.Step),
            Value: values[i],
        }
    }
    return out
}

func SumBuckets(buckets []Bucket) float64 {
    var s float64
    for _, b := range buckets {
        s += b.Value
    }
    return s
}
