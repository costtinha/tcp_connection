package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error listening on port 8080: ", err)
		return
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection")
			continue
		}
		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Println("New connection from:", conn.RemoteAddr())

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error responding:", err)
	}
	request := string(buffer[:n])
	method, path, headers, err := parseRequest(request)
	if err != nil {
		fmt.Println("error parsing request:", err)
		return
	}
	fmt.Printf("Parsed request: Method =%s, Path=%s, Headers=%v\n", method, path, headers)

	response := "HTTP/1.1 200 OK\r\nContent-Length: 12\r\n\r\nHello World!"

	_, err = conn.Write([]byte(response))
	if err != nil {
		fmt.Println("Error responding:", err)
	}
}

func parseRequest(data string) (method, path string, headers map[string]string, err error) {
	lines := strings.Split(data, "\r\n")
	if len(lines) < 1 {
		return "", "", nil, fmt.Errorf("empty request")
	}
	requestLine := strings.Split(lines[0], " ")
	if len(requestLine) != 3 {
		return "", "", nil, fmt.Errorf("invalid request line: %s", lines[0])
	}
	method = requestLine[0]
	path = requestLine[1]

	headers = make(map[string]string)

	for i := 1; i < len(lines); i++ {
		if lines[i] == "" {
			break
		}
		parts := strings.SplitN(lines[i], ": ", 2)
		if len(parts) == 2 {
			headers[parts[0]] = parts[1]
		}
	}

	return method, path, headers, nil

}
