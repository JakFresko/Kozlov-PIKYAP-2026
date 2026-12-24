package main

import (
	"cmp"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Проверяем подсчёт строк и слов на обычной строке вместо файла.
func TestAnalyze(t *testing.T) {
	got := analyze(strings.NewReader("Кот и пёс.\nКот, кот!\n"))
	want := map[string]int{"кот": 3, "и": 1, "пёс": 1}
	if got.Lines != 2 || got.Words != 5 || !reflect.DeepEqual(got.Freq, want) {
		t.Errorf("получено %+v", got)
	}
}

// Проверяем порядок слов и отбор по длине в буквах, а не в байтах.
func TestTopWords(t *testing.T) {
	freq := map[string]int{"дом": 5, "я": 9, "лес": 5, "мир": 7}
	got := topWords(freq, 2, 3)
	want := []WordCount{{"мир", 7}, {"дом", 5}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("получено %v, ожидалось %v", got, want)
	}
}

// Параллельная обработка должна давать тот же результат, что и последовательная,
// при любом числе горутин. Несуществующий файл должен вернуть ошибку.
func TestParallelMatchesSequential(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "missing.txt")}
	for _, name := range []string{"a", "b", "c", "d"} {
		path := filepath.Join(dir, name+".txt")
		if err := os.WriteFile(path, []byte(strings.Repeat("слово "+name+"\n", 100)), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}

	byPath := func(a, b Stats) int { return cmp.Compare(a.Path, b.Path) }
	want := analyzeSequential(paths)
	slices.SortFunc(want, byPath)
	for _, workers := range []int{1, 2, 16} {
		got := analyzeParallel(paths, workers)
		slices.SortFunc(got, byPath)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("при %d горутинах результат отличается", workers)
		}
	}
	if merge(want).Words != 800 {
		t.Errorf("всего слов %d, ожидалось 800", merge(want).Words)
	}
}
