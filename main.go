package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	// check if the user passed a domain as an argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <domain>")
		os.Exit(1)
	}

	target := os.Args[1]

	// make sure the URL starts with https:// so we can inspect TLS
	if !strings.HasPrefix(target, "https://") {
		target = "https://" + target
	}

	// create a custom HTTP client with a timeout so the program doesnt hang forever
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// send the GET request
	resp, err := client.Get(target)
	if err != nil {
		fmt.Printf("Error connecting to %s: %v\n", target, err)
		os.Exit(1)
	}
	// defer makes sure the response body is closed when main() finishes (prevents memory leaks)
	defer resp.Body.Close()

	fmt.Printf("Target: %s\n", target)
	fmt.Printf("Status: %s\n", resp.Status)

}
