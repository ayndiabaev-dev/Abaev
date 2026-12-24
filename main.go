// ABAEV standalone diagnostic engine. This is NOT a VPN or traffic tunnel.
package main

import (
    "encoding/json"
    "flag"
    "log"
    "net"
    "net/http"
    "time"
)

type Health struct {
    Name      string `json:"name"`
    Status    string `json:"status"`
    Timestamp string `json:"timestamp"`
}

func main() {
    addr := flag.String("listen", "127.0.0.1:8787", "local diagnostics API address")
    flag.Parse()

    mux := http.NewServeMux()
    mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(Health{
            Name: "ABAEV Network Engine",
            Status: "ready",
            Timestamp: time.Now().UTC().Format(time.RFC3339),
        })
    })
    mux.HandleFunc("/tcp-check", func(w http.ResponseWriter, r *http.Request) {
        host := r.URL.Query().Get("host")
        if host == "" { host = "1.1.1.1:443" }
        start := time.Now()
        d := net.Dialer{Timeout: 4 * time.Second, KeepAlive: 30 * time.Second}
        conn, err := d.DialContext(r.Context(), "tcp", host)
        elapsed := time.Since(start).Milliseconds()
        if err != nil {
            http.Error(w, err.Error(), http.StatusBadGateway)
            return
        }
        defer conn.Close()
        if tcp, ok := conn.(*net.TCPConn); ok { _ = tcp.SetNoDelay(true) }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]any{
            "host": host, "connect_ms": elapsed, "tcp_nodelay": true,
        })
    })

    log.Printf("ABAEV diagnostic engine listening on %s", *addr)
    log.Fatal(http.ListenAndServe(*addr, mux))
}
