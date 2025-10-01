package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"l216/crawler"
)

func main() {
	// Parse command line arguments
	url := flag.String("url", "", "URL to download (required)")
	output := flag.String("output", "./mirror", "Output directory")
	depth := flag.Int("depth", 3, "Maximum recursion depth")
	workers := flag.Int("workers", 5, "Maximum concurrent workers")
	queue := flag.Int("queue_size", 1000, "Maximum queue size")
	flag.Parse()

	if *url == "" {
		fmt.Println("Error: URL is required")
		flag.Usage()
		os.Exit(1)
	}

	config := crawler.Config{
		URL:        *url,
		OutputDir:  *output,
		MaxDepth:   *depth,
		MaxWorkers: *workers,
		QueueSize:  *queue,
	}

	// Create output directory
	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	fmt.Printf("Starting mirror of %s with depth %d\n", config.URL, config.MaxDepth)
	fmt.Printf("Output directory: %s\n", config.OutputDir)

	// Initialize crawler and start crawling
	cr := crawler.NewCrawler(config)
	if err := cr.Start(); err != nil {
		log.Fatalf("Crawling failed: %v", err)
	}

	fmt.Println("Mirror completed successfully!")
}
