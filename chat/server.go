package chat

import (
    "fmt"
    "log"
    "net"
)

func StartServer(port string) {
    listener, err := net.Listen("tcp", ":"+port)
    if err != nil {
        log.Fatalf("Failed to listen on port %s: %v", port, err)
    }
    defer listener.Close()
    fmt.Printf("Listening on port %s\n", port)

    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Printf("Failed to accept connection: %v", err)
            continue
        }
        mutex.Lock()
        if len(clients) >= maxCli {
            fmt.Fprintln(conn, "Server is full. Please try again later.")
            conn.Close()
            mutex.Unlock()
            continue
        }
        mutex.Unlock()
        go HandleClient(conn)
    }
}
