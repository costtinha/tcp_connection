package main

import (
	"fmt"
	"net"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error connecting to localhost:", err)
		return
	}

	defer conn.Close()

	fmt.Printf("Connected to localhost! \n")

	request := "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n"
	_, err = conn.Write([]byte(request))
	if err != nil {
		fmt.Println("Error sending message: ", err)
	}

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return
	}

	response := string(buffer[:n])
	status, headers, body, err := parseResponse(response)
	if err != nil {
		fmt.Println("Error parsing response:", err)
		return
	}
	fmt.Printf("Parsed response: Status=%s, Headers=%v, Body=%s\n", status, headers, body)

}

func parseResponse(data string) (status string, headers map[string]string, body string, err error) {
	parts := strings.SplitN(data, "\r\n\r\n", 2)
	if len(parts) < 1 {
		return "", nil, "", fmt.Errorf("empty response")
	}
	headerLines := strings.Split(parts[0], "\r\n")
	if len(headerLines) < 1 {
		return "", nil, "", fmt.Errorf("no status line")

	}
	status = headerLines[0]

	headers = make(map[string]string)

	for i := 1; i < len(headerLines); i++ {
		if headerLines[i] == "" {
			break

		}
		headersParts := strings.SplitN(headerLines[i], ": ", 2)
		if len(headersParts) == 2 {
			headers[headersParts[0]] = headersParts[1]
		}
	}

	body = ""

	if len(parts) > 1 {
		body = parts[1]
	}
	return status, headers, body, nil
}
