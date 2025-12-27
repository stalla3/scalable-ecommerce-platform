package client

import (
	"fmt"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// GRPCClientManager manages gRPC connections to backend services
type GRPCClientManager struct {
	connections map[string]*grpc.ClientConn
	mu          sync.RWMutex
}

// NewGRPCClientManager creates a new gRPC client manager
func NewGRPCClientManager() *GRPCClientManager {
	return &GRPCClientManager{
		connections: make(map[string]*grpc.ClientConn),
	}
}

// GetConnection returns a gRPC connection for a service
func (m *GRPCClientManager) GetConnection(serviceName, address string) (*grpc.ClientConn, error) {
	m.mu.RLock()
	if conn, exists := m.connections[serviceName]; exists {
		m.mu.RUnlock()
		return conn, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	// Double check
	if conn, exists := m.connections[serviceName]; exists {
		return conn, nil
	}

	// Create new connection
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", serviceName, err)
	}

	m.connections[serviceName] = conn
	return conn, nil
}

// Close closes all connections
func (m *GRPCClientManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for name, conn := range m.connections {
		if err := conn.Close(); err != nil {
			return fmt.Errorf("failed to close connection to %s: %w", name, err)
		}
		delete(m.connections, name)
	}

	return nil
}

