// Package p2p provides peer-to-peer networking functionality for the distributed file system.
// It defines interfaces and implementations for communication between nodes in the network.
package p2p

// Peer is an interface that represents a remote node in the network.
// It provides an abstraction for different types of network connections
// and peer implementations.
type Peer interface {
	// TODO: Add methods for peer communication, identification, and management
}

// Transport is an interface that handles communication between nodes in the network.
// It provides an abstraction layer that allows different transport protocols
// (TCP, UDP, WebSocket, etc.) to be used interchangeably.
type Transport interface {
	// ListenAndAccept starts the transport layer, listening for incoming connections
	// and accepting them. The implementation details depend on the specific transport
	// protocol being used.
	ListenAndAccept() error
}