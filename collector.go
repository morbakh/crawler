package main

import (
	"fmt"
	"strconv"

	"github.com/PuerkitoBio/goquery"
)

func collectLinksConc(baseURL string, maxPages int) ([]string, error) {
	var links []string

	for i := 0; i <= maxPages; i += 50 {
		pageURL := baseURL + "&s=" + strconv.Itoa(i)

		doc, err := parsePage(pageURL)
		if err != nil {
			return nil, fmt.Errorf("пропускаю страницу %s из-за ошибки: %v", pageURL, err)
		}

		doc.Find(".maintext index ul li").Each(func(i int, s *goquery.Selection) {
			if link, exists := s.Find("a").Attr("href"); exists {
				links = append(links, stihiBaseHost+link)
			}
		})
	}

	return links, nil
}
