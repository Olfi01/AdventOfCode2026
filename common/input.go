package common

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

const baseURL = "https://adventofcode.com/2026/day/%d/input"

func GetInput(day int) (string, error) {
	url := fmt.Sprintf(baseURL, day)
	client := &http.Client{}
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return "", fmt.Errorf("Error creating HTTP request: %w", err)
    }

    // Add the session cookie
	bytes, err := os.ReadFile("common/session.cookie");
	if (err != nil) {
		return "", fmt.Errorf("Failed to read session cookie file: %w", err)
	}
	cookie := string(bytes)
    req.Header.Add("Cookie", fmt.Sprintf("session=%s", cookie))

	resp, err := client.Do(req)
    if err != nil {
        return "", fmt.Errorf("Error making HTTP request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("Unexpected HTTP status: %d", resp.StatusCode)
    }

	body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", fmt.Errorf("Error reading response body: %v", err)
    }

    return string(body), nil
}