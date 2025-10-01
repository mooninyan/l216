package crawler

import (
	"fmt"
	"l216/loader"
	"l216/parser"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Crawler struct {
	config Config
	*loader.Loader
	*parser.Parser
	visitedURLs *sync.Map
	queue       chan *downloadTask
	checkQueue  chan *downloadTask
	wg          sync.WaitGroup
}

type Config struct {
	URL        string
	OutputDir  string
	MaxDepth   int
	MaxWorkers int
	QueueSize  int
}

type downloadTask struct {
	url   string
	depth int
}

func NewCrawler(config Config) *Crawler {
	return &Crawler{
		config: config,
		Loader: loader.NewLoader(&http.Client{
			Timeout: 30 * time.Second,
		}),
		visitedURLs: &sync.Map{},
		queue:       make(chan *downloadTask, config.QueueSize),
		checkQueue:  make(chan *downloadTask, config.QueueSize*10),
	}
}

func (c *Crawler) Start() error {
	defer close(c.queue)
	defer close(c.checkQueue)

	go c.checkWorker()

	// Start worker pool
	for i := 0; i < c.config.MaxWorkers; i++ {
		go c.worker()
	}

	// Add initial URL to queue
	c.wg.Add(1)
	c.queue <- &downloadTask{
		url:   c.config.URL,
		depth: 0,
	}

	// Wait for all workers to complete
	c.wg.Wait()
	c.postProcess()
	return nil
}

func (c *Crawler) postProcess() {
	err := filepath.Walk(c.config.OutputDir, c.RenameTmp)

	if err != nil {
		fmt.Println("dir walk error:", err)
	}

	err = filepath.Walk(c.config.OutputDir, c.ChangeRelativePath)

}

func (c *Crawler) checkWorker() {
	func() {
		for task := range c.checkQueue {
			same := sameDomains(task, c)

			if !same {
				c.wg.Done()
				continue
			}
			if task.depth > c.config.MaxDepth {
				c.wg.Done()
				continue
			}
			if _, visited := c.visitedURLs.LoadOrStore(task.url, struct{}{}); visited {
				c.wg.Done()
				continue
			}

			c.queue <- task
		}
	}()
}

func sameDomains(task *downloadTask, c *Crawler) bool {
	parsed, err := url.Parse(task.url)
	if err != nil {
		return false
	}

	baseParsed, err := url.Parse(c.config.URL)
	if err != nil {
		return false
	}

	// Only download same domain content
	if parsed.Host != baseParsed.Host {
		return false
	}

	return true
}

func (c *Crawler) worker() {
	for task := range c.queue {
		fmt.Printf("Downloading: %s (depth: %d)\n", task.url, task.depth)
		content, contentType, err := c.DownloadURL(task.url)
		fmt.Printf("Downloaded: %s (depth: %d)\n", task.url, task.depth)

		if err != nil {
			fmt.Printf("Error downloading %s: %v\n", task.url, err)
			c.wg.Done()
			continue
		}

		// Save the content
		_, err = c.SaveContent(c.config.OutputDir, task.url, content)
		if err != nil {
			fmt.Printf("Error saving %s: %v\n", task.url, err)
			c.wg.Done()
			continue
		}

		// If it's HTML, parse for links and resources
		if strings.Contains(contentType, "text/html") {
			links, resources, err := c.ExtractLinksAndResources(content, task.url)
			if err != nil {
				fmt.Printf("Error parsing HTML from %s: %v\n", task.url, err)
				c.wg.Done()
				continue
			}

			// Queue linked pages for download
			for _, link := range links {
				if c.ShouldDownload(link, task.url) {
					c.wg.Add(1)
					c.checkQueue <- &downloadTask{
						url:   link,
						depth: task.depth + 1,
					}
				}
			}

			// Download resources
			for _, resource := range resources {
				c.wg.Add(1)
				c.checkQueue <- &downloadTask{
					url:   resource,
					depth: task.depth,
				}
			}
		}
		c.wg.Done()
	}
}
