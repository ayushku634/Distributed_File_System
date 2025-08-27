# Distributed File System

A peer-to-peer distributed file system implementation written in Go, designed to provide fault-tolerant, decentralized file storage and retrieval across multiple nodes.

## 🚀 Features

- **Peer-to-Peer Architecture**: Decentralized network topology with no single point of failure
- **TCP Transport Layer**: Reliable communication between nodes using TCP protocol
- **Modular Design**: Clean separation between transport and application layers
- **Concurrent Handling**: Goroutine-based connection management for high performance
- **Extensible Interface**: Abstract transport interface supporting multiple protocols

## 📋 Table of Contents

- [Architecture](#architecture)
- [Installation](#installation)
- [Usage](#usage)
- [API Reference](#api-reference)
- [Testing](#testing)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

## 🏗️ Architecture

The system is built with a layered architecture:

```
┌─────────────────────────────────────┐
│           Application Layer          │
├─────────────────────────────────────┤
│              P2P Layer              │
│  ┌─────────────────┐ ┌─────────────┐│
│  │   Transport     │ │    Peer     ││
│  │   Interface     │ │  Management ││
│  └─────────────────┘ └─────────────┘│
├─────────────────────────────────────┤
│           TCP Transport             │
├─────────────────────────────────────┤
│            Network Layer            │
└─────────────────────────────────────┘
```

### Core Components

- **Transport Interface**: Abstract layer for different communication protocols
- **TCPTransport**: TCP-based implementation of the transport interface
- **TCPPeer**: Represents a remote node connected via TCP
- **Peer Management**: Handles peer discovery and connection lifecycle

## 🛠️ Installation

### Prerequisites

- Go 1.21 or higher
- Git

### Clone and Build

```bash
# Clone the repository
git clone https://github.com/ayushku634/Distributed_File_System.git
cd Distributed_File_System

# Install dependencies
go mod download

# Build the project
make build
```

## 🎯 Usage

### Running the Server

Start a node listening on port 3000:

```bash
# Using Makefile
make run

# Or directly
go run main.go
```

The server will start listening for incoming TCP connections on `:3000`.

### Testing Connectivity

You can test the connection using netcat:

```bash
# Connect to the running node
nc localhost 3000
```

### Configuration

The system can be configured by modifying the listen address in `main.go`:

```go
tr := p2p.NewTCPTransport(":3000") // Change port as needed
```

## 📚 API Reference

### Transport Interface

```go
type Transport interface {
    ListenAndAccept() error
}
```

### TCPTransport

```go
// Create a new TCP transport
func NewTCPTransport(listenAddr string) *TCPTransport

// Start listening and accepting connections
func (t *TCPTransport) ListenAndAccept() error
```

### TCPPeer

```go
// Create a new TCP peer
func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer
```

## 🧪 Testing

Run the test suite:

```bash
# Run all tests
make test

# Run tests with verbose output
go test ./... -v

# Run specific package tests
go test ./p2p -v
```

### Test Coverage

- TCP transport initialization
- Connection handling
- Peer management
- Error handling scenarios

## 👨‍💻 Development

### Project Structure

```
.
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── Makefile               # Build automation
├── bin/                   # Compiled binaries
│   └── fs
└── p2p/                   # P2P networking package
    ├── transport.go       # Transport interface definition
    ├── tcp_transport.go   # TCP transport implementation
    └── tcp_transport_test.go # TCP transport tests
```

### Adding New Features

1. **New Transport Protocol**: Implement the `Transport` interface
2. **Peer Discovery**: Extend the peer management system
3. **File Operations**: Add file storage and retrieval functionality
4. **Consensus**: Implement distributed consensus algorithms

### Code Style

- Follow Go best practices and idioms
- Use meaningful variable and function names
- Add comprehensive tests for new features
- Document public APIs with comments

## 🚧 Roadmap

- [ ] File storage and retrieval operations
- [ ] Peer discovery mechanism
- [ ] Data replication strategies
- [ ] Consensus algorithm implementation
- [ ] Web API for file operations
- [ ] Monitoring and metrics
- [ ] Docker containerization

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Setup

```bash
# Clone your fork
git clone https://github.com/yourusername/Distributed_File_System.git

# Add upstream remote
git remote add upstream https://github.com/ayushku634/Distributed_File_System.git

# Install development dependencies
go mod download

# Run tests
make test
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👤 Author

**Ayush Kumar**
- GitHub: [@ayushku634](https://github.com/ayushku634)

## 🙏 Acknowledgments

- Go community for excellent networking libraries
- Distributed systems research and literature
- Open source P2P implementations for inspiration

---

⭐ **Star this repository if you found it helpful!**