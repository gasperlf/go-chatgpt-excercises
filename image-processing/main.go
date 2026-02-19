package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
)

func main() {

	// ask for the number of workers and jobs
	numWorkers := flag.Int("workers", 3, "Number of workers")

	typeTransformer := flag.String("type", "text", "Type of transformer: text,image, grayScale")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	jobs := make(chan Job, 10)
	results := make(chan Result, 10)
	var wg sync.WaitGroup

	switch *typeTransformer {
	case "text":
		runText(ctx, *numWorkers, jobs, results, &wg)
	case "image":
		runImage(ctx, *numWorkers, jobs, results, &wg)
	case "grayScale":
		runGrayScale(ctx, *numWorkers, jobs, results, &wg)
	default:
		panic("Invalid type transformer")
	}

	go func() {
		for res := range results {
			if res.Err != nil {
				fmt.Println(res.Err)
			} else {
				fmt.Printf("[SUCCESS] Job [%d: %s]\n", res.JobID, res.Output)
			}
		}
	}()

	wg.Wait()
	close(results)
}

func runText(ctx context.Context, numWorkers int, jobs chan Job, results chan Result, wg *sync.WaitGroup) {
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, wg, UpperCaseTransformer{})
	}

	go func() {
		defer close(jobs)
		for i := 0; i < 100; i++ {
			select {
			case <-ctx.Done():
				return
			case jobs <- Job{ID: i, Input: "this is an input test " + fmt.Sprint(i)}:
			}
		}
	}()
}

func runImage(ctx context.Context, numWorkers int, jobs chan Job, results chan Result, wg *sync.WaitGroup) {
	transformer := ResizedImageTransformer{
		Width:  800,
		Height: 600,
		OutDir: "./images/out/",
	}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, wg, transformer)
	}

	loadImageJobs(ctx, jobs)
}

func runGrayScale(ctx context.Context, numWorkers int, jobs chan Job, results chan Result, wg *sync.WaitGroup) {
	transformer := GrayScaleTransformer{OutDir: "./images/out/"}
	// The worker startup remains IDENTICAL
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, i, jobs, results, wg, transformer)
	}

	loadImageJobs(ctx, jobs)
}

func loadImageJobs(ctx context.Context, jobs chan Job) {
	go func() {
		defer close(jobs)
		inputDir := "./images/in"
		files, err := os.ReadDir(inputDir)
		if err != nil {
			panic(err)
		}
		for i, file := range files {
			if !file.IsDir() && strings.HasSuffix(file.Name(), ".png") {
				filePath := filepath.Join(inputDir, file.Name())
				select {
				case <-ctx.Done():
					return
				case jobs <- Job{ID: i, Input: filePath}:
				}
			}
		}
		fmt.Printf("All images processed %d \n", len(files))
	}()
}
