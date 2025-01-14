package chat

import (
    "fmt"
    "time"
)

func broadcastCon(message string, sender *Client) {
    mutex.Lock()
    defer mutex.Unlock()

    formattedMessage := fmt.Sprintf("\n%s\n", message)
    for _, client := range clients {
        if client != sender {
            fmt.Fprint(client.conn, formattedMessage)
            fmt.Fprintf(client.conn, "[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.name)
        }
    }
}

func broadcastMessage(message string, sender *Client) {
    mutex.Lock()
    defer mutex.Unlock()
    senderTime := time.Now().Format("2006-01-02 15:04:05")
    formattedMessage := fmt.Sprintf("[%s][%s]:%s", senderTime, sender.name, message) 
    history = append(history, formattedMessage) 
    formattedMessage += "\n" 
    for _, client := range clients {
        if client != sender {
            fmt.Fprint(client.conn, "\n",formattedMessage)
            fmt.Fprintf(client.conn, "[%s][%s]:", time.Now().Format("2006-01-02 15:04:05"), client.name)
        }
    }
}
