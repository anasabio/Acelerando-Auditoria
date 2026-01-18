package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

/*
========================
 Domínio
========================
*/

type Event struct {
	UserID string `json:"user_id"`
	Action string `json:"action"`
}

type Report struct {
	TotalEvents int
	TotalErrors int
	mu          sync.Mutex
}

func NewReport() *Report {
	return &Report{}
}

// ❌ NÃO thread-safe
func (r *Report) AddEvent(e Event) {
	r.TotalEvents++
}

// ❌ NÃO thread-safe
func (r *Report) AddError() {
	r.TotalErrors++
}

// ✅ Thread-safe
func (r *Report) AddEventSafe(e Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TotalEvents++
}

// ✅ Thread-safe
func (r *Report) AddErrorSafe() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.TotalErrors++
}

type ProcessResult struct {
	Event *Event
	Err   error
}

/*
========================
 Mock de Dados
========================
*/

func GenerateMockFiles(dir string, numFiles, linesPerFile int) ([]string, error) {
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, numFiles)

	for i := 0; i < numFiles; i++ {
		path := filepath.Join(dir, fmt.Sprintf("log_%d.json", i))
		f, err := os.Create(path)
		if err != nil {
			return nil, err
		}

		w := bufio.NewWriter(f)
		for j := 0; j < linesPerFile; j++ {
			// 5% de linhas inválidas
			if rand.Intn(100) < 5 {
				w.WriteString("{invalid json}\n")
				continue
			}
			ev := Event{
				UserID: fmt.Sprintf("user-%d", rand.Intn(1000)),
				Action: "click",
			}
			b, _ := json.Marshal(ev)
			w.WriteString(string(b) + "\n")
		}
		w.Flush()
		f.Close()
		files = append(files, path)
	}
	return files, nil
}

/*
========================
 Parte 1 – Síncrona
========================
*/

func ProcessSequential(files []string) *Report {
	report := NewReport()

	for _, file := range files {
		processFile(file, func(ev Event) {
			report.AddEvent(ev)
		}, func() {
			report.AddError()
		})
	}
	return report
}

/*
========================
 Parte 2 – Concorrência Ingênua (ERRADA)
========================
*/

func ProcessConcurrentNaive(files []string) *Report {
	report := NewReport()
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(f string) {
			defer wg.Done()
			processFile(f, func(ev Event) {
				// ❌ DATA RACE AQUI
				report.AddEvent(ev)
			}, func() {
				// ❌ DATA RACE AQUI
				report.AddError()
			})
		}(file)
	}

	wg.Wait()
	return report
}

/*
========================
 Parte 3 – Mutex
========================
*/

func ProcessConcurrentMutex(files []string) *Report {
	report := NewReport()
	var wg sync.WaitGroup

	for _, file := range files {
		wg.Add(1)
		go func(f string) {
			defer wg.Done()
			processFile(f, func(ev Event) {
				report.AddEventSafe(ev)
			}, func() {
				report.AddErrorSafe()
			})
		}(file)
	}

	wg.Wait()
	return report
}

/*
========================
 Parte 4 – Pipeline (Worker Pool)
========================
*/

func ProcessPipeline(files []string, numWorkers int) *Report {
	jobs := make(chan string, len(files))
	results := make(chan ProcessResult, 1000)

	var wg sync.WaitGroup

	// Fan-out (workers)
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for file := range jobs {
				processFile(file, func(ev Event) {
					results <- ProcessResult{Event: &ev}
				}, func() {
					results <- ProcessResult{Err: fmt.Errorf("invalid")}
				})
			}
		}()
	}

	// Fan-in (aggregator)
	report := NewReport()
	done := make(chan struct{})

	go func() {
		for res := range results {
			if res.Err != nil {
				report.AddError()
			} else {
				report.AddEvent(*res.Event)
			}
		}
		close(done)
	}()

	// Envio dos jobs
	for _, f := range files {
		jobs <- f
	}
	close(jobs)

	wg.Wait()
	close(results)
	<-done

	return report
}

/*
========================
 Utilitário
========================
*/

func processFile(
	filename string,
	onEvent func(Event),
	onError func(),
) {
	f, err := os.Open(filename)
	if err != nil {
		onError()
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var ev Event
		if err := json.Unmarshal(scanner.Bytes(), &ev); err != nil {
			onError()
			continue
		}
		onEvent(ev)
	}
}

/*
========================
 main()
========================
*/

func main() {
	rand.Seed(time.Now().UnixNano())

	dir := "./logs"
	files, err := GenerateMockFiles(dir, 100, 10_000)
	if err != nil {
		panic(err)
	}

	run := func(name string, fn func() *Report) {
		start := time.Now()
		report := fn()
		elapsed := time.Since(start)
		fmt.Printf(
			"%-30s | Events: %d | Errors: %d | Time: %v\n",
			name,
			report.TotalEvents,
			report.TotalErrors,
			elapsed,
		)
	}

	run("Parte 1 – Síncrono", func() *Report {
		return ProcessSequential(files)
	})

	run("Parte 2 – Concorrente Ingênuo", func() *Report {
		return ProcessConcurrentNaive(files)
	})

	run("Parte 3 – Mutex", func() *Report {
		return ProcessConcurrentMutex(files)
	})

	run("Parte 4 – Pipeline", func() *Report {
		return ProcessPipeline(files, 8)
	})
}
