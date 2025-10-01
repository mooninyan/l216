package loader

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type Loader struct {
	client *http.Client
}

func NewLoader(client *http.Client) *Loader {
	return &Loader{client: client}
}

func (c *Loader) DownloadURL(urlStr string) ([]byte, string, error) {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; WgetMirror/1.0)")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("HTTP status %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	return content, resp.Header.Get("Content-Type"), nil
}

func (c *Loader) SaveContent(outputDir, urlStr string, content []byte) (string, error) {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}

	// Build local file path
	path := parsedURL.Path
	if path == "" || path == "/" {
		path = "/index"
	}

	// Remove leading slash
	path = strings.TrimPrefix(path, "/")

	// Create directory structure
	fullPath := filepath.Join(outputDir, parsedURL.Host, path)
	dir := filepath.Dir(fullPath)
	if err = os.MkdirAll(dir, 0755); err != nil {
		fmt.Println("[err.MakeDirAll]", err)
		return "", err
	}
	lastElement := filepath.Base(fullPath)
	if !strings.Contains(lastElement, ".") {
		fullPath = fullPath + ".tmp"
	}
	if err = os.WriteFile(fullPath, content, 0755); err != nil {
		fmt.Printf("[err.WriteFile] dir %s, fullPath %s\n", dir, fullPath)

		return "", err
	}

	return fullPath, nil
}

func (c *Loader) RenameTmp(path string, info os.FileInfo, err error) error {
	if err != nil {
		return err
	}

	if !info.IsDir() && strings.EqualFold(filepath.Ext(info.Name()), ".tmp") {
		newName := strings.TrimSuffix(info.Name(), ".tmp")
		newPath := filepath.Join(filepath.Dir(path), newName)

		var file *os.File
		file, err = os.Open(path)
		if err != nil {
			fmt.Println("error while opening", path)
			return err
		}
		scanner := bufio.NewScanner(file)

		if scanner.Scan() {
			line := scanner.Text()
			if strings.Contains(line, "<!DOCTYPE html>") {
				file.Close()
				err = os.Rename(path, newPath+".html")
			} else {
				err = os.Rename(path, newPath)
			}
			if err != nil {
				fmt.Printf("renaming failed: %s -> %s\n", path, newPath)
				return err
			}
		} else {
			if err = scanner.Err(); err != nil {
				fmt.Println("Ошибка чтения файла:", err)
			} else {
				fmt.Println("Файл пустой")
			}
		}

	}
	return nil
}
