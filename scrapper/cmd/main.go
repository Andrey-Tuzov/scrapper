package main

import (
	"fmt"
	flaghandler "html-downloader/flag-handler"
	"html-downloader/loader"
	"html-downloader/modifier"
)


func main() {
	config, err := flaghandler.ParseFlags()
	if err != nil {
		panic(err)
	}

	htmlString, err := loader.DownloadHTML(*config)
	if err != nil {
		panic(err)
	}

	modifiedHtmlString, err := modifier.AddKeywordAttribute(htmlString, config.Keyword)
	if err != nil {
		panic(err)
	}

	err = loader.SaveHTML(modifiedHtmlString)
	if err != nil {
		panic(err)
	}

	fmt.Println("Сайт успешно скачан")
}