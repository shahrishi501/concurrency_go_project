package main

import (
	"fmt"
	"os"
)

func worker(jobs <-chan string, results chan<- string) {
	for url := range jobs {
		title, err := fetchURLs(url)
		if err != nil {
			results <- fmt.Sprintf("Error fetching %s: %v", url, err)
			continue
		}
		results <- fmt.Sprintf("%s → %s", url, title)
	}
}

func main() {
	args := os.Args[1:]

	jobs := make(chan string, len(args)) //urls
	results := make(chan string, len(args)) //title results

	numWorkers := 5

	for w := 1; w <= numWorkers; w++ {
		go worker(jobs, results)
	}

	for _, u := range args {
		jobs <- u
	}
	close(jobs) // ✅ signal workers no more jobs

	// collect results
	for i := 0; i < len(args); i++ {
		fmt.Println(<-results)
	}


}