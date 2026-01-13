package main

import (
	"fmt"
	"os"
)

func saveEntry(filename string, entry Entry) error {
	// Открываем файл для добавления (если не существует - создается)
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("ошибка открытия файла: %v", err)
	}
	defer file.Close()

	_, err = fmt.Fprintf(file, "*****\n\n%s\n%s\n%s\n\n", entry.Header, entry.Text, entry.Url)
	if err != nil {
		return fmt.Errorf("ошибка записи в файл: %w", err)
	}

	return nil
}
