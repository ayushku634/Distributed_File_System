// Package main provides the entry point for the Distributed File System node.
// It initializes the P2P transport layer and starts listening for connections
// from other nodes in the distributed network.
package main

import (
	"log"

	"github.com/ayushku634/Distributed_File_System/p2p"
)

func main() {
	// Initialize TCP transport to listen on port 3000
	// This creates a new node that can accept connections from other peers
	tr := p2p.NewTCPTransport(":3000")

	// Start the transport layer - this will begin listening for incoming connections
	// and spawn goroutines to handle each peer connection
	if err := tr.ListenAndAccept(); err != nil {
		log.Fatalf("Failed to start transport layer: %v", err)
	}

	log.Println("Distributed File System node started successfully")
	log.Println("Listening for peer connections on :3000")
	log.Println("Press Ctrl+C to stop the node")

	// Keep the main goroutine alive to prevent the program from exiting
	// The transport layer runs in background goroutines
	select {}
}