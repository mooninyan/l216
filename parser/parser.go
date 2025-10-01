package parser

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Parser struct {
}

func (c *Parser) ExtractLinksAndResources(content []byte, baseURL string) ([]string, []string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
	if err != nil {
		return nil, nil, err
	}

	var links []string
	var resources []string

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, nil, err
	}

	// Extract links (a, area tags)
	doc.Find("a[href], area[href]").Each(func(i int, s *goquery.Selection) {
		if href, exists := s.Attr("href"); exists {
			absoluteURL := c.resolveURL(href, base)
			if absoluteURL != "" {
				links = append(links, absoluteURL)
			}
		}
	})

	// Extract resources (img, script, link, source tags)
	resourceSelectors := []string{
		"img[src]", "script[src]", "link[href]", "source[src]",
		"audio[src]", "video[src]", "track[src]", "iframe[src]",
	}

	for _, selector := range resourceSelectors {
		doc.Find(selector).Each(func(i int, s *goquery.Selection) {
			var resourceURL string
			if s.Is("link") {
				resourceURL, _ = s.Attr("href")
			} else {
				resourceURL, _ = s.Attr("src")
				if resourceURL == "" {
					resourceURL, _ = s.Attr("href")
				}
			}

			if resourceURL != "" {
				absoluteURL := c.resolveURL(resourceURL, base)
				if absoluteURL != "" {
					resources = append(resources, absoluteURL)
				}
			}
		})
	}

	return links, resources, nil
}

func (c *Parser) resolveURL(relativeURL string, base *url.URL) string {
	if relativeURL == "" || strings.HasPrefix(relativeURL, "#") {
		return ""
	}

	parsed, err := url.Parse(relativeURL)
	if err != nil {
		return ""
	}

	// Resolve relative URL
	resolved := base.ResolveReference(parsed)
	return resolved.String()
}

func (c *Parser) ShouldDownload(urlStr string, baseURL string) bool {
	parsed, err := url.Parse(urlStr)
	if err != nil {
		return false
	}

	baseParsed, err := url.Parse(baseURL)
	if err != nil {
		return false
	}

	// Only download same domain content
	if parsed.Host != baseParsed.Host {
		return false
	}

	// Skip common non-downloadable URLs
	skipExtensions := []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".zip", ".rar"}
	for _, ext := range skipExtensions {
		if strings.HasSuffix(parsed.Path, ext) {
			return false
		}
	}

	// Skip mailto, javascript, etc.
	if parsed.Scheme == "mailto" || parsed.Scheme == "javascript" {
		return false
	}

	return true
}

func (c *Parser) ChangeRelativePath(path string, info os.FileInfo, err1 error) error {
	if err1 != nil {
		return err1
	}
	if !info.IsDir() && strings.EqualFold(filepath.Ext(info.Name()), ".html") {
		content, err := os.ReadFile(path)
		if err != nil {
			fmt.Println("error opening content", path)
			return err
		}

		doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
		if err != nil {
			fmt.Println("error html content", path)
			return err
		}
		doc.Find("a[href], area[href], link[href], script[src]").Each(func(i int, s *goquery.Selection) {
			if href, exists := s.Attr("href"); exists {
				hrefEdit(href, s, path)
			}
			if src, exists := s.Attr("src"); exists {
				srcEdit(src, s, path)
			}
		})
		newContent, err := doc.Html()
		if err != nil {
			fmt.Println("error получения HTML", err)
			return err
		}
		err = os.WriteFile(path, []byte(newContent), info.Mode())
		if err != nil {
			fmt.Println("ошибка записи файла", path)
			return err
		}
	}
	return nil
}

func srcEdit(src string, s *goquery.Selection, path string) {
	if !strings.HasPrefix(src, "/") {
		return
	}
	prefix := createPrefix(path)
	s.SetAttr("src", fmt.Sprintf("%s.%s", prefix, src))
}

func hrefEdit(href string, s *goquery.Selection, path string) {
	if !strings.HasPrefix(href, "/") {
		return
	}

	// Add subdirectories
	prefix := createPrefix(path)

	if href == "/" {
		s.SetAttr("href", fmt.Sprintf("%s./index.html", prefix))
		return
	}
	// Set html for files without extension
	if !strings.Contains(filepath.Base(href), ".") {
		s.SetAttr("href", fmt.Sprintf("%s.%s.html", prefix, href))
		return
	}
	s.SetAttr("href", fmt.Sprintf("%s.%s", prefix, href))
}

func createPrefix(path string) string {
	count := strings.Count(path, string(filepath.Separator)) - 2
	prefix := ""
	if count == 1 {
		prefix = "."
	} else if count > 1 {
		prefix = strings.Repeat("../", count-1) + "."
	}
	return prefix
}
