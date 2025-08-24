package flaghandler

import (
	"html-downloader/config"
	"flag"
	"fmt"
)

func ParseFlags() (*config.Config, error) {
	urlFlag := flag.String("url", "", "Ссылка на сайт")
	keywordFlag := flag.String("keyword", "", "Значение, которое будет указано в атрибуте keyword")
	flag.Parse()

	config := config.Config{
		URL: *urlFlag,
		Keyword: *keywordFlag,
	}

	if config.URL == "" {
		return nil, fmt.Errorf("не указан url")
	}

	if config.Keyword == "" {
		return nil, fmt.Errorf("не указан keyword")
	}

	return &config, nil
}

