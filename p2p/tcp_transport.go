package p2p

import (
	"fmt"
	"net"
	"sync"
)

// TCPPeer represents a remote node connected via TCP.
// It encapsulates the TCP connection and tracks whether the connection
// was initiated by this node (outbound) or by the remote node (inbound).
type TCPPeer struct {
	// conn is the underlying TCP connection to the peer
	conn net.Conn

	// outbound indicates the direction of connection establishment:
	// true if we dialed and established the connection (outbound)
	// false if we accepted an incoming connection (inbound)
	outbound bool
}

// NewTCPPeer creates a new TCPPeer instance with the given connection and direction.
//
// Parameters:
//   - conn: the established TCP connection to the peer
//   - outbound: true if this is an outbound connection, false if inbound
//
// Returns:
//   - *TCPPeer: a new TCPPeer instance
func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		conn:     conn,
		outbound: outbound,
	}
}

// TCPTransport implements the Transport interface using TCP as the underlying protocol.
// It manages TCP connections, handles incoming connection requests, and maintains
// a registry of connected peers.
type TCPTransport struct {
	// listenAddress is the address (host:port) on which the transport listens
	listenAddress string
	
	// listener is the TCP listener for accepting incoming connections
	listener net.Listener

	// mu provides thread-safe access to the peers map
	mu sync.RWMutex
	
	// peers maintains a registry of all connected peers, indexed by their network address
	peers map[net.Addr]Peer
}

// NewTCPTransport creates a new TCPTransport instance configured to listen
// on the specified address.
//
// Parameters:
//   - listenAddr: the address to listen on (e.g., ":3000" or "localhost:3000")
//
// Returns:
//   - *TCPTransport: a new TCPTransport instance ready to be started
func NewTCPTransport(listenAddr string) *TCPTransport {
	return &TCPTransport{
		listenAddress: listenAddr,
		peers:         make(map[net.Addr]Peer),
	}
}

// ListenAndAccept implements the Transport interface. It starts listening for
// incoming TCP connections on the configured address and spawns goroutines
// to handle each accepted connection.
//
// Returns:
//   - error: any error that occurred while setting up the listener
func (t *TCPTransport) ListenAndAccept() error {
	var err error

	t.listener, err = net.Listen("tcp", t.listenAddress)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", t.listenAddress, err)
	}

	fmt.Printf("TCP transport listening on %s\n", t.listenAddress)
	go t.startAcceptLoop()
	return nil
}

// startAcceptLoop runs in a separate goroutine and continuously accepts
// incoming TCP connections. For each accepted connection, it spawns a new
// goroutine to handle the connection.
func (t *TCPTransport) startAcceptLoop() {
	for {
		conn, err := t.listener.Accept()
		if err != nil {
			fmt.Printf("TCP accept error: %s\n", err)
			continue
		}

		fmt.Printf("New incoming connection from %s\n", conn.RemoteAddr())
		go t.handleConn(conn)
	}
}

// handleConn processes an individual TCP connection by creating a TCPPeer
// and managing the peer lifecycle. Currently, it creates the peer and logs
// the connection. Future implementations will handle peer registration,
// message processing, and cleanup.
//
// Parameters:
//   - conn: the established TCP connection to handle
func (t *TCPTransport) handleConn(conn net.Conn) {
	peer := NewTCPPeer(conn, false) // false because this is an incoming connection
	
	// TODO: Add peer to the peers registry
	// TODO: Implement message handling protocol
	// TODO: Handle connection cleanup on disconnect
	
	fmt.Printf("New peer established: %s (inbound: %t)\n", conn.RemoteAddr(), !peer.outbound)
}
