package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
)

func main() {
	url := "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions"
	payload := []byte(`{"model":"gemini-2.0-flash","messages":[{"role":"user","content":"hello"}]}`)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer AIzaSyAuZOmTQTiCseLng7zvvJf6bI2mGlfRfgw")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %s\nBody: %s\n", resp.Status, string(body))
}
