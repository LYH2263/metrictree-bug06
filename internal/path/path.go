package path

import (
    "strings"
)

const sep = "/"

func Join(parts ...string) string {
    clean := make([]string, 0, len(parts))
    for _, p := range parts {
        p = strings.Trim(p, sep)
        if p != "" {
            clean = append(clean, p)
        }
    }
    if len(clean) == 0 {
        return "/"
    }
    return sep + strings.Join(clean, sep)
}

func Split(path string) []string {
    path = strings.Trim(path, sep)
    if path == "" {
        return nil
    }
    return strings.Split(path, sep)
}

func Parent(path string) string {
    path = strings.Trim(path, sep)
    i := strings.LastIndex(path, sep)
    if i <= 0 {
        return ""
    }
    return sep + path[:i]
}

func Base(path string) string {
    path = strings.Trim(path, sep)
    i := strings.LastIndex(path, sep)
    if i < 0 {
        return path
    }
    return path[i+1:]
}

func HasPrefix(path, prefix string) bool {
    path = Normalize(path)
    prefix = Normalize(prefix)
    if prefix == "/" {
        return path != ""
    }
    if path == prefix {
        return true
    }
    return strings.HasPrefix(path, prefix+sep)
}

func Normalize(path string) string {
    if path == "" {
        return "/"
    }
    if !strings.HasPrefix(path, sep) {
        path = sep + path
    }
    parts := Split(path)
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        p = strings.TrimSpace(p)
        if p != "" && p != "." {
            out = append(out, p)
        }
    }
    if len(out) == 0 {
        return "/"
    }
    return sep + strings.Join(out, sep)
}

func IsChild(parent, child string) bool {
    parent = Normalize(parent)
    child = Normalize(child)
    if parent == child {
        return false
    }
    return HasPrefix(child, parent)
}

func Descendants(root string, paths []string) []string {
    root = Normalize(root)
    var out []string
    for _, p := range paths {
        np := Normalize(p)
        if np == root || HasPrefix(np, root) {
            out = append(out, np)
        }
    }
    return out
}
