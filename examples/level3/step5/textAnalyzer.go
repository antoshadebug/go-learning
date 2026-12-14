package main

import (
	"fmt"
	"sort"
	"strings"
)

func getTopWords(wordMap map[string]int, n int) []string {
	if n > len(wordMap) {
		n = len(wordMap)
	}
	topWord := []string{}
	for key := range wordMap {
		topWord = append(topWord, key)
	}
	sort.Slice(topWord, func(i, j int) bool {
		return wordMap[topWord[i]] > wordMap[topWord[j]]
	})
	return topWord[:n]
}

func AnalyzeText(text string) {
	text = strings.ToLower(text)
	newText := strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == '.' || r == ',' || r == '!' || r == '?'
	})
	count := len(newText)
	frequentWord := ""
	frequentWordCount := 0
	wordMap := make(map[string]int)
	for _, value := range newText { // записали слова в мап как ключ и значение как количество слов
		wordMap[value]++
	}

	countUnique := len(wordMap) // просмотр уникальных слов

	for key, value := range wordMap { // поиск слова которое чаще всего встречается, его запись и колечество которое оно встречается
		if value > frequentWordCount {
			frequentWordCount = value
			frequentWord = key
		}
	}
	topWord := getTopWords(wordMap, 5)
	result := fmt.Sprintf("Количество слов: %d\nКоличество уникальных слов: %d\nСамое часто встречающееся слово: \"%s\" (встречается %d раз)\n",
		count, countUnique, frequentWord, frequentWordCount)
	fmt.Print(result)
	fmt.Println("Топ-5 самых часто встречающихся слов:")
	for _, word := range topWord {
		fmt.Printf("\"%s\": %d раз\n", word, wordMap[word])
	}
}

func main() {
	fmt.Println("========== ТЕСТ 1: Обычный текст ==========")
	AnalyzeText("Привет мир! Привет Go. Мир прекрасен, Go интересен!")

	fmt.Println("\n========== ТЕСТ 2: Разный регистр ==========")
	AnalyzeText("Go go GO Golang golang HELLO hello World world")

	fmt.Println("\n========== ТЕСТ 3: Разные разделители ==========")
	AnalyzeText("яблоко, банан! груша? яблоко. банан, груша!")

	fmt.Println("\n========== ТЕСТ 4: Много повторений ==========")
	AnalyzeText("кот кот кот собака собака мышь мышь мышь мышь птица лиса волк тигр")

	fmt.Println("\n========== ТЕСТ 5: Длинный текст ==========")
	AnalyzeText("Сегодня хорошая погода! Сегодня светит солнце. Погода прекрасная, солнце яркое! Хорошая погода радует людей.")
}
