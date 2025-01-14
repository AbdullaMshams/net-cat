package chat

import (
    "bufio"
    "fmt"
    "log"
    "net"
    "os"
    "strings"
    "time"
)

func HandleClient(conn net.Conn) {
    defer conn.Close()

    file, err := os.Open("linux.txt")
    if err != nil {
        log.Fatalf("Failed to open file: %v", err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    fmt.Fprintf(conn, "Welcome to TCP Chat!\n")
    for scanner.Scan() {
        line := scanner.Text()
        fmt.Fprintln(conn, line)
    }

    fmt.Fprintf(conn, "Please enter your name: ")
    clientScanner := bufio.NewScanner(conn)
    var name string
    for {
        if clientScanner.Scan() {
            name = clientScanner.Text()
            name = strings.TrimSpace(name)
            if name == "" {
                fmt.Fprintln(conn, "Name cannot be empty. Please enter a valid name:")
                conn.Close()
                continue
            }

            if isNameTaken(name) {
                fmt.Fprintf(conn, "The name '%s' is already taken. Please choose another name:\n", name)
                conn.Close()
                continue
            }
            break
        }
    }

    client := &Client{conn: conn, name: name}
    mutex.Lock()
    clients[conn] = client
    mutex.Unlock()
    joinMessage := fmt.Sprintf("%s has joined our chat...", name)
    broadcastCon(joinMessage, client) 

    
    mutex.Lock()
    for _, msg := range history {
        fmt.Fprintln(conn, msg)
    }
    mutex.Unlock()

    fmt.Fprintf(conn, "Hello %s! You can now start chatting.\n", name)
    fmt.Fprintf(conn, "[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), name)

  
    for clientScanner.Scan() {
        msg := clientScanner.Text()
        if strings.TrimSpace(msg) != "" {
        broadcastMessage(msg, client)
    }
    fmt.Fprintf(conn, "[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.name)
    }

    leftMessage := fmt.Sprintf("%s has left our chat...", name)
    broadcastCon(leftMessage, client)

    mutex.Lock()
    delete(clients, conn)
    mutex.Unlock()

    if err := clientScanner.Err(); err != nil {
        log.Println("Error reading from client:", err)
    }
}

func isNameTaken(name string) bool {
    mutex.Lock()
    defer mutex.Unlock()
    for _, client := range clients {
        if client.name == name {
            return true
        }
    }
    return false
}
