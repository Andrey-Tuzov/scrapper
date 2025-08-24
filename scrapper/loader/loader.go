package loader

import (
	"fmt"
	"html-downloader/config"
	"io"
	"time"

	"net/http"
	"net/url"
	"os"
)


func DownloadHTML(config config.Config) (string, error) {

	parsedUrl, err := url.Parse(config.URL)
	if err != nil {
		return "", fmt.Errorf("не удалось распарсить ссылку на сайт: %w", err)
	}

	hostname := parsedUrl.Hostname()
	if hostname == "" {
		return "", fmt.Errorf("неверная ссылка на сайт")
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	req, err := http.NewRequest("GET", config.URL, nil)
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	response, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ошибка выполнения запроса: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("неверный статус код ответа: %d %s", response.StatusCode, response.Status)
	}

	htmlString, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("ошибка чтения тела ответа: %w", err)
	}

	return string(htmlString), nil

}

func SaveHTML(htmlString string) error {
	if err := os.WriteFile("/html/index.html", []byte(htmlString), 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %w", err)
	}
	return nil
}
