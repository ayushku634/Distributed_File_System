package p2p

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestTCPTransport verifies that NewTCPTransport correctly initializes
// a TCPTransport instance with the provided listen address.
func TestTCPTransport(t *testing.T) {
	listenAddr := ":4000"
	tr := NewTCPTransport(listenAddr)

	// Verify that the transport was initialized with the correct listen address
	assert.Equal(t, listenAddr, tr.listenAddress, "Listen address should match the provided address")
	
	// Verify that the peers map is initialized
	assert.NotNil(t, tr.peers, "Peers map should be initialized")
	assert.Empty(t, tr.peers, "Peers map should be empty initially")
}

// TestTCPPeer verifies that NewTCPPeer correctly initializes a TCPPeer
// with the provided connection and outbound flag.
func TestTCPPeer(t *testing.T) {
	// Note: This test uses nil for conn since we're only testing the structure
	// In a real scenario, you would use a mock connection or actual net.Conn
	peer := NewTCPPeer(nil, true)
	
	assert.NotNil(t, peer, "TCPPeer should not be nil")
	assert.True(t, peer.outbound, "Outbound flag should be set correctly")
	
	// Test inbound peer
	inboundPeer := NewTCPPeer(nil, false)
	assert.False(t, inboundPeer.outbound, "Inbound peer should have outbound=false")
}