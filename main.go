package textanalizer

import (
	"fmt"
	"sort"
	"strings"
)

// getTopWords принимает мапу частотности и возвращает слайс из топ-n слов по убыванию частоты.
func getTopWords(wordMap map[string]int, n int) []string {
	// Создаем структуру для удобной сортировки пары "слово-количество"
	type wordCount struct {
		word  string
		count int
	}

	var pairs []wordCount
	for k, v := range wordMap {
		pairs = append(pairs, wordCount{word: k, count: v})
	}

	// Сортируем слайс по убыванию количества (count)
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].count > pairs[j].count
	})

	// Собираем топ-n слов
	var topWords []string
	for i := 0; i < n && i < len(pairs); i++ {
		topWords = append(topWords, pairs[i].word)
	}

	return topWords
}

// AnalyzeText анализирует текст и выводит статистику в консоль.
func AnalyzeText(text string) {
	// Функция-разделитель для strings.FieldsFunc
	// Разделяет по пробелам, точкам, запятым, восклицательным и вопросительным знакам
	isSeparator := func(r rune) bool {
		return r == ' ' || r == '.' || r == ',' || r == '!' || r == '?'
	}

	// Разбиваем текст на слова по заданным разделителям
	words := strings.FieldsFunc(text, isSeparator)

	totalWords := len(words)
	wordMap := make(map[string]int)

	// Подсчитываем частоту слов в нижнем регистре
	for _, w := range words {
		loweredWord := strings.ToLower(w)
		wordMap[loweredWord]++
	}

	uniqueWords := len(wordMap)

	// Получаем топ-5 самых частых слов
	top5 := getTopWords(wordMap, 5)

	// Самое часто встречающееся слово — это первый элемент в топе
	mostFrequentWord := top5[0]
	mostFrequentCount := wordMap[mostFrequentWord]

	// Выводим результаты в строго заданном формате
	fmt.Printf("Количество слов: %d\n", totalWords)
	fmt.Printf("Количество уникальных слов: %d\n", uniqueWords)
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", mostFrequentWord, mostFrequentCount)
	fmt.Println("Топ-5 самых часто встречающихся слов:")

	for _, word := range top5 {
		fmt.Printf("\"%s\": %d раз\n", word, wordMap[word])
	}
}

func main() {
	AnalyzeText("one two two three three three four four four four five five five five five")
	AnalyzeText("Go очень очень очень ОЧЕНЬ ОчЕнь очень оЧЕНь классный классный! go просто, ну просто классный. GO Классный!")
	AnalyzeText("Я так люблю море. Я на море. Я так люблю. Море! Я море!!! ЛЮБЛЮ МОРЕ")
}
