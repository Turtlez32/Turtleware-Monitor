package main

import (
	"fmt"
)

func main() {
	messages := make(chan string, 3)

	sendMessage("Hello", messages)
	sendMessage("World", messages)
	sendMessage("Turtleware", messages)

	fmt.Printf("Message Length: %d\n", len(messages))
	fmt.Printf("Message Size: %d\n", cap(messages))

	receiveMessage(messages)
	receiveMessage(messages)
	receiveMessage(messages)

	fmt.Printf("Message Length: %d\n", len(messages))
	fmt.Printf("Message Size: %d\n", cap(messages))
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessage(messages <-chan string) {
	message := <-messages
	fmt.Println(message)
}
