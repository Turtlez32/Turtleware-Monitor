package main

import (
	"fmt"
	"sync"
)

func main() {
	wg := sync.WaitGroup{}
	messages := make(chan string, 3)

	wg.Add(1)
	go produceMessages(messages, &wg)
	wg.Add(1)
	go produceMessagesHostname(messages, &wg)
	wg.Add(1)
	go produceMessagesIP(messages, &wg)

	go receiveMessages(messages)

	wg.Wait()
	
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessages(messages <-chan string) {
	for message := range messages {
		fmt.Println("Received message:", message)
	}
}

func produceMessages(messages chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	messageList := []string{"Hello", "World", "Turtleware", "Monitor", "System"}

	for _, message := range messageList {
		sendMessage(message, messages)
	}
}

func produceMessagesHostname(messages chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	messageList := []string{"filestorage", "proxmox", "adguard", "filestorage"}
	for _, message := range messageList {
		sendMessage(message, messages)
	}
}

func produceMessagesIP(messages chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	messageList := []string{"10.3.40.174", "10.3.40.175", "10.3.40.176", "10.3.40.177"}
	for _, message := range messageList {
		sendMessage(message, messages)
	}
}
