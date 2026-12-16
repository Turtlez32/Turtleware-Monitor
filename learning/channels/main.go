package main

import (
	"fmt"
)

func main() {
	messages := make(chan string, 3)

	go produceMessages(messages)

	go receiveMessages(messages)
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessages(messages <-chan string) {
	for message := range messages {
		fmt.Println("Received message:", message)
	}
}

func produceMessages(messages chan<- string) {
	messageList := []string{"Hello", "World", "Turtleware", "Monitor", "System"}

	for _, message := range messageList {
		sendMessage(message, messages)
	}
	close(messages)
}
