package processor

import (
	"reloaded/helpers"
	"strings"
)

func ProcessQuotes(text string) string {
	return helpers.QuotesRegex.ReplaceAllStringFunc(text, func(match string) string {
		// Удаляем внешние пробелы для анализа
		trimmedMatch := strings.TrimSpace(match)
		if len(trimmedMatch) < 2 {
			return match
		}

		// Определяем тип кавычки
		quoteChar := trimmedMatch[0:1]
		if quoteChar != "'" && quoteChar != `"` {
			return match
		}

		// Извлекаем содержимое между кавычками
		content := trimmedMatch[1 : len(trimmedMatch)-1]
		trimmedContent := strings.TrimSpace(content)
		
		// Проверяем на артикли (a/an/the)
		if isArticle(trimmedContent) {
			// Получаем следующее слово после кавычек
			nextWord := getNextWord(text, match)
			
			// Корректируем артикль при необходимости
			correctedArticle := correctArticle(trimmedContent, nextWord)
			
			// Возвращаем исправленный артикль в кавычках
			return quoteChar + correctedArticle + quoteChar
		}
		
		// Остальная обработка (как раньше)
		if strings.Contains(content, quoteChar) {
			return match
		}
		
		if trimmedContent == "" {
			return match
		}
		
		return quoteChar + trimmedContent + quoteChar
	})
}

func isArticle(word string) bool {
	lower := strings.ToLower(word)
	return lower == "a" || lower == "an" || lower == "the"
}

func correctArticle(article, nextWord string) string {
	if len(nextWord) == 0 {
		return article
	}
	
	firstLetter := strings.ToLower(nextWord[0:1])
	needsAn := strings.ContainsAny(firstLetter, "aeiouh")
	
	current := strings.ToLower(article)
	
	switch {
	case current == "a" && needsAn:
		return "an"
	case current == "an" && !needsAn:
		return "a"
	default:
		return article
	}
}

func getNextWord(text, match string) string {
	pos := strings.Index(text, match) + len(match)
	if pos >= len(text) {
		return ""
	}
	
	remaining := text[pos:]
	fields := strings.Fields(remaining)
	if len(fields) > 0 {
		return fields[0]
	}
	return ""
}
