// Программа textstat обходит папку, считает строки и слова в текстовых файлах,
// находит самые частые слова и сравнивает последовательную обработку
// с параллельной.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// findFiles находит все файлы .txt в папке и во вложенных папках.
func findFiles(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.ToLower(filepath.Ext(path)) == ".txt" {
			paths = append(paths, path)
		}
		return nil
	})
	return paths, err
}

// measure выполняет обработку три раза и возвращает результат и лучшее время.
// Первый запуск обычно медленнее: файлы ещё не попали в кэш системы.
// Если замерить способы по одному разу, первый из них окажется в проигрыше.
func measure(process func() []Stats) ([]Stats, time.Duration) {
	var all []Stats
	var best time.Duration
	for i := range 3 {
		start := time.Now()
		all = process()
		elapsed := time.Since(start)
		if i == 0 || elapsed < best {
			best = elapsed
		}
	}
	return all, best
}

func main() {
	// Параметры командной строки: имя, значение по умолчанию, описание.
	dir := flag.String("dir", "texts", "папка с текстовыми файлами")
	top := flag.Int("top", 10, "сколько частых слов показать")
	minLen := flag.Int("min", 5, "минимальная длина слова в списке частых")
	workers := flag.Int("workers", runtime.NumCPU(), "число горутин-обработчиков")
	flag.Parse()

	if *top < 0 || *workers < 1 {
		fmt.Fprintln(os.Stderr, "Ошибка: top не может быть отрицательным, а workers должен быть не меньше 1")
		os.Exit(1)
	}

	paths, err := findFiles(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
	if len(paths) == 0 {
		fmt.Println("В папке нет файлов .txt")
		return
	}

	_, seqTime := measure(func() []Stats { return analyzeSequential(paths) })
	all, parTime := measure(func() []Stats { return analyzeParallel(paths, *workers) })

	// Горутины заканчивают в случайном порядке, поэтому сортируем по имени файла.
	slices.SortFunc(all, func(a, b Stats) int { return cmp.Compare(a.Path, b.Path) })

	fmt.Printf("%8s %9s  %s\n", "Строк", "Слов", "Файл")
	for _, s := range all {
		if s.Err != nil {
			fmt.Printf("%18s  %s: %v\n", "ошибка", s.Path, s.Err)
			continue
		}
		fmt.Printf("%8d %9d  %s\n", s.Lines, s.Words, s.Path)
	}
	total := merge(all)
	fmt.Printf("%8d %9d  %s\n", total.Lines, total.Words, "всего")

	fmt.Printf("\nСамые частые слова (от %d букв):\n", *minLen)
	for i, w := range topWords(total.Freq, *top, *minLen) {
		fmt.Printf("%3d. %-12s %d\n", i+1, w.Word, w.Count)
	}

	fmt.Printf("\nПоследовательно: %v\n", seqTime.Round(time.Millisecond))
	fmt.Printf("Параллельно:     %v (горутин: %d)\n", parTime.Round(time.Millisecond), *workers)
	fmt.Printf("Ускорение: в %.1f раза\n", float64(seqTime)/float64(parTime))
}
