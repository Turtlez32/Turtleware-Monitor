package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	wgProducer := sync.WaitGroup{}
	wgReceiver := sync.WaitGroup{}
	messages := make(chan string, 3)

	wgReceiver.Add(1)
	go receiveMessages(messages, &wgReceiver)
	wgProducer.Add(1)
	go produceMessages(messages, &wgProducer)
	wgProducer.Add(1)
	go produceMessagesHostname(messages, &wgProducer)
	wgProducer.Add(1)
	go produceMessagesIP(messages, &wgProducer)
	
	wgProducer.Wait() // Wait for all producer goroutines to complete

	wgReceiver.Add(1)
	go closeWhenDone(messages, &wgReceiver)

	wgReceiver.Wait() // Wait for all receiver goroutines to complete
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessages(messages <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	
	for message := range messages {
		time.Sleep(100 * time.Millisecond)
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

func closeWhenDone(messages chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("Closing Messages Channel")
	close(messages)
}
