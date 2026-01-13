package main

import (
	"fmt"
)

func main() {
	var (
		linksCollection []string
		authorUrl       = stihiBaseHost + "avtor/dashkov"
	)

	linksCollection, err := collectLinksConc(authorUrl, 3500)
	if err != nil {
		fmt.Printf("ошибка сбора ссылок %v", err)
		return
	}

	total := len(linksCollection)
	fmt.Println(total)

	for i, entryUrl := range linksCollection {
		entryPage, err := parsePage(entryUrl)
		if err != nil {
			fmt.Printf("ошибка парсинга страницы %v", err)
			continue
		}

		err = saveEntry("archive.txt", readEntry(entryPage, entryUrl))
		if err != nil {
			fmt.Printf("не удалось сохранить запись %s: %v", entryUrl, err)
		}

		if i%100 == 0 {
			fmt.Println(i)
		}
	}
}
