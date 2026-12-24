package main

import "sync"

// analyzeSequential обрабатывает файлы по одному, друг за другом.
func analyzeSequential(paths []string) []Stats {
	var all []Stats
	for _, path := range paths {
		all = append(all, analyzeFile(path))
	}
	return all
}

// analyzeParallel обрабатывает файлы одновременно в нескольких горутинах.
//
// Схема работы:
//
//	пути к файлам -> канал jobs -> workers горутин -> канал results -> срез all
//
// Горутины не меняют общие переменные, а передают данные друг другу по каналам,
// поэтому блокировки (мьютексы) здесь не нужны.
func analyzeParallel(paths []string, workers int) []Stats {
	jobs := make(chan string)   // задания: пути к файлам
	results := make(chan Stats) // готовые результаты

	// Запускаем обработчики. Каждый берёт из канала следующий путь,
	// анализирует файл и отправляет результат. Цикл по каналу закончится,
	// когда канал jobs закроют и заданий в нём не останется.
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for path := range jobs {
				results <- analyzeFile(path)
			}
		})
	}

	// Отдельная горутина раздаёт задания. Если делать это в основной,
	// программа зависнет: обработчики будут ждать, пока кто-то заберёт
	// результаты, а основная горутина — пока кто-то возьмёт задание.
	go func() {
		for _, path := range paths {
			jobs <- path
		}
		close(jobs)
	}()

	// Когда все обработчики закончат, закрываем канал результатов,
	// чтобы завершился цикл ниже.
	go func() {
		wg.Wait()
		close(results)
	}()

	var all []Stats
	for stats := range results {
		all = append(all, stats)
	}
	return all
}
