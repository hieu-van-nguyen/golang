package main

import "fmt"

type Server struct {
	Host string
	Port int
}

type Option func(*Server)

func WithPort(p int) Option { return func(s *Server) { s.Port = p } }

func NewServer(opts ...Option) *Server {
	s := &Server{Host: "localhost", Port: 80}
	for _, o := range opts {
		o(s)
	}
	return s
}

func main() {
	fmt.Println(*NewServer())
	fmt.Println(*NewServer(WithPort(9000)))
}
