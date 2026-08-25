package aggregate

import "math"

type Reducer func([]float64) float64

var Reducers = map[Kind]Reducer{
    KindSum:   sumReducer,
    KindAvg:   avgReducer,
    KindMax:   maxReducer,
    KindMin:   minReducer,
    KindCount: countReducer,
}

func sumReducer(v []float64) float64 {
    var s float64
    for _, x := range v {
        s += x
    }
    return s
}

func avgReducer(v []float64) float64 {
    if len(v) == 0 {
        return 0
    }
    return sumReducer(v) / float64(len(v))
}

func maxReducer(v []float64) float64 {
    if len(v) == 0 {
        return 0
    }
    m := v[0]
    for _, x := range v[1:] {
        if x > m {
            m = x
        }
    }
    return m
}

func minReducer(v []float64) float64 {
    if len(v) == 0 {
        return 0
    }
    m := v[0]
    for _, x := range v[1:] {
        if x < m {
            m = x
        }
    }
    return m
}

func countReducer(v []float64) float64 {
    return float64(len(v))
}

func ApplyReducer(kind Kind, values []float64) float64 {
    fn, ok := Reducers[kind]
    if !ok {
        return sumReducer(values)
    }
    return fn(values)
}

func Normalize(v float64) float64 {
    if math.IsNaN(v) || math.IsInf(v, 0) {
        return 0
    }
    return v
}
