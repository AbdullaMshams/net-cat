package chat

import (
    "net"
    "sync"
)

var (
    clients = make(map[net.Conn]*Client)
    mutex   sync.Mutex
    maxCli  = 10
    history []string
)

type Client struct {
    conn net.Conn
    name string
}
