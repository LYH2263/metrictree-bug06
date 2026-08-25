package validate

import (
    "errors"
    "math"
    "strings"
)

var ErrBad = errors.New("validate: bad input")

func NodePath(path string) error {
    if path == "" {
        return ErrBad
    }
    if len(path) > 512 {
        return ErrBad
    }
    if strings.ContainsAny(path, "\n\r\x00") {
        return ErrBad
    }
    if !strings.HasPrefix(path, "/") {
        return ErrBad
    }
    return nil
}

func MetricName(name string) error {
    if name == "" || len(name) > 128 {
        return ErrBad
    }
    if strings.ContainsAny(name, "/\n\r\x00") {
        return ErrBad
    }
    return nil
}

func MetricValue(v float64) error {
    if math.IsNaN(v) || math.IsInf(v, 0) {
        return ErrBad
    }
    return nil
}

type NodeInput struct {
    Path   string
    Parent string
    Local  map[string]float64
}

func Node(n NodeInput) error {
    if err := NodePath(n.Path); err != nil {
        return err
    }
    if n.Parent != "" {
        if err := NodePath(n.Parent); err != nil {
            return err
        }
    }
    for k, v := range n.Local {
        if err := MetricName(k); err != nil {
            return err
        }
        if err := MetricValue(v); err != nil {
            return err
        }
    }
    return nil
}

func Attach(parent, child string) error {
    if err := NodePath(child); err != nil {
        return err
    }
    if parent != "" {
        if err := NodePath(parent); err != nil {
            return err
        }
    }
    return nil
}
