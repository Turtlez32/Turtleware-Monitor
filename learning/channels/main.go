package main

import (
	"fmt"
	"time"
)
func main() {
	messages := make(chan string)

	go sendMessage("Hello", messages)

	go receiveMessage(messages)

	time.Sleep(1 * time.Second) // Wait for goroutines to finish
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessage(messages <-chan string) {
	message := <-messages
	fmt.Println(message)
}