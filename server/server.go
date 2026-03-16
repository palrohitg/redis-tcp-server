package server

import (
	"context"
	"errors"
	"log"
	"net"
	"strings"
	"sync"
)

// ConnectionHandler handles a single accepted TCP connection.
type ConnectionHandler interface {
	Handle(conn net.Conn)
}

// Server owns TCP listener lifecycle and delegates connection handling.
type Server struct {
	port    string
	handler ConnectionHandler
}

// New creates a server for the given port and connection handler.
func New(port string, handler ConnectionHandler) *Server {
	return &Server{port: port, handler: handler}
}

// Run starts accepting TCP connections until the context is canceled.
func (s *Server) Run(ctx context.Context) error {
	if s.handler == nil {
		return errors.New("connection handler is nil")
	}

	listenAddr := s.port
	if !strings.HasPrefix(listenAddr, ":") {
		listenAddr = ":" + listenAddr
	}

	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}
	defer listener.Close()

	log.Printf("🚀 TCP Server running on %s", listenAddr)

	var wg sync.WaitGroup

	// Stop accepting new connections when shutdown is requested.
	go func() {
		<-ctx.Done()
		_ = listener.Close()
	}()

	for {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			if ctx.Err() != nil || errors.Is(acceptErr, net.ErrClosed) {
				break
			}
			log.Printf("⚠️ Connection error: %v", acceptErr)
			continue
		}

		wg.Add(1)
		go func(c net.Conn) {
			defer wg.Done()
			s.handler.Handle(c)
		}(conn)
	}

	wg.Wait()
	return nil
}
