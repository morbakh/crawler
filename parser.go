package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

func parsePage(url string) (*goquery.Document, error) {
	time.Sleep(10 * time.Millisecond)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	res, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("ошибка HTTP запроса: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("статус ответа: %d %s", res.StatusCode, res.Status)
	}

	utf8Reader, err := charset.NewReader(res.Body, res.Header.Get("Content-Type"))
	if err != nil {
		return nil, fmt.Errorf("ошибка преобразования кодировки: %v", err)
	}

	doc, err := goquery.NewDocumentFromReader(utf8Reader)
	if err != nil {
		return nil, fmt.Errorf("ошибка парсинга страницы: %v", err)
	}
	return doc, nil
}

func readEntry(doc *goquery.Document, entryUrl string) Entry {
	entry := Entry{
		Header: doc.Find(".maintext index h1").Text(),
		Text:   doc.Find(".maintext index .text").Text(),
		Url:    entryUrl,
	}
	return entry
}
