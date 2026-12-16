package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	// 1. Create the producer WaitGroup.
	wgProducer := sync.WaitGroup{}
	
    // 2. Create the buffered channel.
	messages := make(chan string, 3)

    // 3. Register all three producers.
	wgProducer.Add(1)
	go produceMessages(messages, &wgProducer)
	wgProducer.Add(1)
	go produceMessagesHostname(messages, &wgProducer)
	wgProducer.Add(1)
	go produceMessagesIP(messages, &wgProducer)

    // 4. Launch all three producer goroutines.

    // 5. Launch the closeWhenDone function
	go closeWhenDone(messages, &wgProducer)

    // 6. Call receiveMessages normally.
	receiveMessages(messages)

    // 7. Print "All messages processed".
	fmt.Println("All messages processed")
}

func sendMessage(message string, messages chan<- string) {
	messages <- message
}

func receiveMessages(messages <-chan string) {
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

func closeWhenDone(messages chan<- string, wg *sync.WaitGroup) {

    // 1. Wait for all producers to finish.
    wg.Wait()

    // 2. Close the channel.
    close(messages)
}