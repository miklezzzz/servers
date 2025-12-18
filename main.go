package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/fcgi"

	"github.com/gorilla/websocket"
	"github.com/quic-go/quic-go/http3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const addr = "127.0.0.1:9090"

type server struct {
	UnimplementedGreeterServer
}

func (s *server) SayHello(ctx context.Context, in *HelloRequest) (*HelloReply, error) {
	return &HelloReply{Message: "Hello " + in.GetName()}, nil
}

func main() {
	typ := flag.String("type", "", "type of the server: http1/http2/http3/grpc/websockets/fcgi")
	flag.Parse()
	if len(*typ) == 0 {
		log.Fatal("the \"type\" flag is not set")
	}

	switch *typ {
	case "http1":
		serveHTTP1()

	case "http2":
		serveHTTP2()

	case "http3":
		serveHTTP3()

	case "grpc":
		serveGRPC()

	case "fcgi":
		servFCGI()

	case "websockets":
		serverWebSockets()

	default:
		log.Fatalf("Unknown server type - %s", *typ)
	}
}

func serverWebSockets() {
	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Fatalf("Upgrade error: %v", err)
			return
		}
		defer conn.Close()

		for {
			mt, message, err := conn.ReadMessage()
			if err != nil {
				break
			}

			log.Printf("Received: %s\n", message)
			conn.WriteMessage(mt, message)
		}
	})

	log.Printf("websockets server is listening on %s", addr)
	http.ListenAndServe(addr, nil)
}

func serveGRPC() {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	s := grpc.NewServer()
	RegisterGreeterServer(s, &server{})

	reflection.Register(s)

	log.Printf("GRPC server is listening on %s", addr)
	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

func serveHTTP3() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from HTTP3!\n")
	})

	log.Printf("HTTP3 server is listening on %s", addr)
	err := http3.ListenAndServeQUIC(addr, "cert.pem", "key.pem", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func serveHTTP2() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from HTTP2!\n")
	})

	log.Printf("HTTP2 server is listening on %s", addr)
	if err := http.ListenAndServeTLS(addr, "cert.pem", "key.pem", nil); err != nil {
		log.Fatal(err)
	}
}

func serveHTTP1() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from HTTP1!\n")
	})

	log.Printf("HTTP1 server is listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

func servFCGI() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hello from FastCGI!\n")
	})

	l, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("FastCGI server is listening on %s", addr)
	fcgi.Serve(l, nil)
}
