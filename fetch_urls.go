package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
)

func fetchURLs(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "",err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
        return "", fmt.Errorf("failed to fetch %s: %s", url, resp.Status)
    }

	body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }

	html := string(body)

	re := regexp.MustCompile(`<title>(.*?)</title>`)
	match := re.FindStringSubmatch(html)
	if len(match) < 2 {
        return "", fmt.Errorf("no title found at %s", url)
    }

    title := strings.TrimSpace(match[1])

	return title, nil
}