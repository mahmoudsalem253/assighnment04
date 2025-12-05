package main

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

type Client struct {
	id   int
	ch   chan string
	conn net.Conn
}

var (
	clients = make(map[int]*Client)
	mu      sync.Mutex
	nextID  = 1
)

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	fmt.Println("Server running on :8080")

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}

		go handleClient(conn)
	}
}

func handleClient(conn net.Conn) {
	mu.Lock()
	id := nextID
	nextID++
	client := &Client{id: id, ch: make(chan string, 10), conn: conn}
	clients[id] = client
	mu.Unlock()

	// Notify others
	broadcast(fmt.Sprintf("User %d joined", id), id)

	// Goroutine that sends messages to this client
	go func(c *Client) {
		for msg := range c.ch {
			fmt.Fprintln(c.conn, msg)
		}
	}(client)

	// Read incoming messages
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		text := scanner.Text()
		broadcast(fmt.Sprintf("User %d: %s", id, text), id)
	}

	// Client disconnected
	mu.Lock()
	delete(clients, id)
	close(client.ch)
	mu.Unlock()

	broadcast(fmt.Sprintf("User %d left", id), id)
	conn.Close()
}

func broadcast(message string, senderID int) {
	mu.Lock()
	defer mu.Unlock()

	for id, client := range clients {
		if id != senderID {
			client.ch <- message
		}
	}
}
