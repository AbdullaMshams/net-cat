package main

import (
    "fmt"
    "os"
    "netcat/chat"
)

func main() {
    var port string
    if len(os.Args) == 2 {
        port = os.Args[1]
    } else if len(os.Args) == 1 {
        port = "8989"
    } else {
        fmt.Println("USAGE: go run .")
        fmt.Println("OR")
        fmt.Println("USAGE: go run . [port]")
        os.Exit(1)
    }
    chat.StartServer(port)
}
