package main

import (
	"bufio"
	"cmp"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

// maxLine — самая длинная строка файла, которую готов принять Scanner (10 МБ).
// По умолчанию его предел 64 КБ, а в книгах абзац может быть одной длинной строкой.
const maxLine = 10 * 1024 * 1024

// Stats хранит результат анализа одного файла.
type Stats struct {
	Path  string         // путь к файлу
	Lines int            // число строк
	Words int            // число слов
	Freq  map[string]int // сколько раз встретилось каждое слово
	Err   error          // ошибка чтения или nil, если всё прошло хорошо
}

// WordCount — слово и число его повторений.
type WordCount struct {
	Word  string
	Count int
}

// analyzeFile открывает файл и считает по нему статистику.
// Ошибка не останавливает программу, а сохраняется в поле Err:
// один нечитаемый файл не должен мешать обработать остальные.
func analyzeFile(path string) Stats {
	file, err := os.Open(path)
	if err != nil {
		return Stats{Path: path, Err: err}
	}
	// defer откладывает вызов до выхода из функции, поэтому файл
	// закроется при любом исходе.
	defer file.Close()

	stats := analyze(file)
	stats.Path = path
	return stats
}

// analyze считает строки и слова из любого источника данных.
// Параметр имеет тип io.Reader — это интерфейс, которому подходят и файл,
// и обычная строка. Благодаря этому функцию легко проверить в тестах без файлов.
func analyze(r io.Reader) Stats {
	stats := Stats{Freq: make(map[string]int)}

	// Scanner читает данные построчно и не загружает файл в память целиком.
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, maxLine)
	for scanner.Scan() {
		stats.Lines++
		// Всё, что не буква, считается разделителем слов.
		words := strings.FieldsFunc(scanner.Text(), func(c rune) bool {
			return !unicode.IsLetter(c)
		})
		for _, word := range words {
			stats.Words++
			stats.Freq[strings.ToLower(word)]++
		}
	}
	stats.Err = scanner.Err()
	return stats
}

// merge складывает статистику по всем файлам в одну общую.
// Файлы с ошибкой пропускаются.
func merge(all []Stats) Stats {
	total := Stats{Freq: make(map[string]int)}
	for _, s := range all {
		if s.Err != nil {
			continue
		}
		total.Lines += s.Lines
		total.Words += s.Words
		for word, count := range s.Freq {
			total.Freq[word] += count
		}
	}
	return total
}

// topWords возвращает n самых частых слов длиной не меньше minLen букв.
func topWords(freq map[string]int, n, minLen int) []WordCount {
	var words []WordCount
	for word, count := range freq {
		// Длину считаем в рунах (символах), а не в байтах:
		// русская буква в UTF-8 занимает два байта.
		if len([]rune(word)) >= minLen {
			words = append(words, WordCount{word, count})
		}
	}
	// Сначала частые слова, при равенстве — по алфавиту.
	slices.SortFunc(words, func(a, b WordCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Word, b.Word))
	})
	return words[:min(n, len(words))]
}
