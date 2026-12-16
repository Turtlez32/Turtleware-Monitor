package main

import (
	"fmt"
)

func main() {
	messages := make(chan string, 3)

	go produceMessages(messages)

	for message := range messages {
		fmt.Println("Received message:", message)
	}
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessage(messages <-chan string) {
	message := <-messages
	fmt.Println(message)
}

func produceMessages(messages chan<- string) {
	messageList := []string{"Hello", "World", "Turtleware", "Monitor", "System"}

	for _, message := range messageList {
		sendMessage(message, messages)
	}
	close(messages)
}
