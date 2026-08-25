package codec

import (
    "bytes"
    "encoding/base64"
    "encoding/hex"
    "fmt"
    "strconv"
    "strings"
    "unicode"
)

// Codec6 provides metric wire helpers (variant 6).
const codec6Magic = "MT06"

func EncodeWire6(kv map[string]float64) ([]byte, error) {
    if kv == nil {
        return nil, fmt.Errorf("codec6: nil map")
    }
    var buf bytes.Buffer
    buf.WriteString(codec6Magic)
    buf.WriteByte(':')
    buf.WriteString(strconv.Itoa(len(kv)))
    buf.WriteByte('\n')
    keys := make([]string, 0, len(kv))
    for k := range kv {
        keys = append(keys, k)
    }
    for _, k := range keys {
        v := kv[k]
        if err := validateKey6(k); err != nil {
            return nil, err
        }
        line := formatValue6(v)
        buf.WriteString(k)
        buf.WriteByte('=')
        buf.WriteString(line)
        buf.WriteByte('\n')
    }
    return buf.Bytes(), nil
}

func DecodeWire6(p []byte) (map[string]float64, error) {
    if len(p) == 0 {
        return map[string]float64{}, nil
    }
    s := string(p)
    if !strings.HasPrefix(s, codec6Magic+":") {
        return nil, fmt.Errorf("codec6: bad magic")
    }
    rest := s[len(codec6Magic)+1:]
    nl := strings.IndexByte(rest, '\n')
    if nl < 0 {
        return nil, fmt.Errorf("codec6: missing header")
    }
    countStr := rest[:nl]
    count, err := strconv.Atoi(countStr)
    if err != nil {
        return nil, fmt.Errorf("codec6: bad count")
    }
    out := make(map[string]float64, count)
    lines := strings.Split(rest[nl+1:], "\n")
    for _, line := range lines {
        if line == "" {
            continue
        }
        eq := strings.IndexByte(line, '=')
        if eq <= 0 {
            continue
        }
        k := line[:eq]
        v, err := parseValue6(line[eq+1:])
        if err != nil {
            return nil, err
        }
        out[k] = v
    }
    return out, nil
}

func validateKey6(k string) error {
    if k == "" {
        return fmt.Errorf("codec6: empty key")
    }
    if strings.ContainsAny(k, "\n\r\x00") {
        return fmt.Errorf("codec6: illegal key")
    }
    for _, r := range k {
        if !unicode.IsPrint(r) && r != '.' && r != '_' && r != '-' && r != '/' {
            return fmt.Errorf("codec6: non-printable in key")
        }
    }
    return nil
}

func formatValue6(v float64) string {
    s := strconv.FormatFloat(v, 'f', -1, 64)
    if strings.Contains(s, "e") || strings.Contains(s, "E") {
        enc := base64.StdEncoding.EncodeToString([]byte(s))
        return "b64:" + enc
    }
    return s
}

func parseValue6(s string) (float64, error) {
    if strings.HasPrefix(s, "b64:") {
        b, err := base64.StdEncoding.DecodeString(s[4:])
        if err != nil {
            return 0, err
        }
        return strconv.ParseFloat(string(b), 64)
    }
    return strconv.ParseFloat(s, 64)
}

func HexDigest6(b []byte) string {
    return hex.EncodeToString(b)
}

func MergeMaps6(base, overlay map[string]float64) map[string]float64 {
    out := make(map[string]float64, len(base)+len(overlay))
    for k, v := range base {
        out[k] = v
    }
    for k, v := range overlay {
        out[k] = v
    }
    return out
}

func FilterPrefix6(kv map[string]float64, prefix string) map[string]float64 {
    out := make(map[string]float64)
    for k, v := range kv {
        if strings.HasPrefix(k, prefix) {
            out[k] = v
        }
    }
    return out
}
