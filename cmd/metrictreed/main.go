package main

import (
    "encoding/json"
    "flag"
    "io"
    "log"
    "net/http"
    "os"
    "path/filepath"
    "strings"

    "github.com/LYH2263/go-metrictree"
)

func main() {
    addr := flag.String("addr", ":8242", "listen")
    node := flag.String("node", "local", "node id")
    flag.Parse()

    tr, err := metrictree.New(metrictree.Options{NodeID: *node, AuditPath: "audit"})
    if err != nil {
        log.Fatal(err)
    }
    defer tr.Close()

    web := "web"
    if _, err := os.Stat(web); err != nil {
        web = filepath.Join("..", "..", "web")
    }

    mux := http.NewServeMux()
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(web))))
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            http.NotFound(w, r)
            return
        }
        http.ServeFile(w, r, filepath.Join(web, "index.html"))
    })
    mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, tr.Health())
    })
    mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, tr.Stats())
    })
    mux.HandleFunc("/api/nodes", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            writeJSON(w, tr.ListNodes())
        case http.MethodPost:
            body, err := io.ReadAll(r.Body)
            if err != nil {
                http.Error(w, err.Error(), 400)
                return
            }
            var req struct {
                Path   string             `json:"path"`
                Parent string             `json:"parent"`
                Local  map[string]float64 `json:"local"`
            }
            if err := json.Unmarshal(body, &req); err != nil {
                http.Error(w, err.Error(), 400)
                return
            }
            if err := tr.Attach(r.Context(), req.Path, req.Parent, req.Local); err != nil {
                http.Error(w, err.Error(), 500)
                return
            }
            writeJSON(w, map[string]string{"status": "attached", "path": req.Path})
        case http.MethodDelete:
            path := r.URL.Query().Get("path")
            if path == "" {
                http.Error(w, "missing path", 400)
                return
            }
            if err := tr.Detach(r.Context(), path); err != nil {
                http.Error(w, err.Error(), 400)
                return
            }
            writeJSON(w, map[string]string{"status": "detached"})
        default:
            http.Error(w, "method", http.StatusMethodNotAllowed)
        }
    })
    mux.HandleFunc("/api/rollup/", func(w http.ResponseWriter, r *http.Request) {
        path := strings.TrimPrefix(r.URL.Path, "/api/rollup/")
        if path == "" {
            http.NotFound(w, r)
            return
        }
        rolled, err := tr.RollUp(r.Context(), "/"+path)
        if err != nil {
            http.Error(w, err.Error(), 404)
            return
        }
        writeJSON(w, rolled)
    })
    mux.HandleFunc("/api/subtree/", func(w http.ResponseWriter, r *http.Request) {
        root := strings.TrimPrefix(r.URL.Path, "/api/subtree/")
        if root == "" {
            root = "/"
        } else {
            root = "/" + root
        }
        res, err := tr.QuerySubtree(r.Context(), root)
        if err != nil {
            http.Error(w, err.Error(), 404)
            return
        }
        writeJSON(w, res)
    })
    mux.HandleFunc("/api/export.csv", func(w http.ResponseWriter, r *http.Request) {
        csv, err := tr.ExportCSV(r.Context())
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        w.Header().Set("Content-Type", "text/csv")
        w.Write(csv)
    })

    log.Printf("metrictreed %s", *addr)
    log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(v)
}
