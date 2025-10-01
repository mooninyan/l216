package crawler

import "testing"

func TestCrawler(t *testing.T) {
	config := Config{
		URL:        "https://webscraper.io/test-sites/e-commerce/static",
		OutputDir:  "mirror",
		MaxDepth:   1,
		MaxWorkers: 5,
	}

	crawler := NewCrawler(config)

	t.Run("base test", func(t *testing.T) {
		crawler.Start()
	})
}
