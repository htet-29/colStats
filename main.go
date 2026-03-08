package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"golang.org/x/sync/errgroup"
)

func main() {
	// Verify and parse arguments
	op := flag.String("op", "sum", "Operation to be executed")
	column := flag.Int("col", 1, "CSV column on which to execute operation")
	flag.Parse()

	if err := run(flag.Args(), *op, *column, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(filenames []string, op string, column int, out io.Writer) error {
	var opFunc statsFunc

	if len(filenames) == 0 {
		return ErrNoFiles
	}

	if column < 1 {
		return fmt.Errorf("%w: %d", ErrInvalidColumn, column)
	}

	switch op {
	case "sum":
		opFunc = sum
	case "avg":
		opFunc = avg
	case "min":
		opFunc = min
	case "max":
		opFunc = max
	default:
		return fmt.Errorf("%w: %s", ErrInvalidOperation, op)
	}

	// Initialize the group and a context that cancels on first error
	g, ctx := errgroup.WithContext(context.Background())

	filesCh := make(chan string)
	resCh := make(chan []float64)

	// 1. Producer: Send filenames to workers
	g.Go(func() error {
		defer close(filesCh)
		for _, fname := range filenames {
			select {
			case filesCh <- fname:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})

	// 2. Workers: Process files concurrently
	for i := 0; i < runtime.NumCPU(); i++ {
		g.Go(func() error {
			for fname := range filesCh {
				f, err := os.Open(fname)
				if err != nil {
					return fmt.Errorf("cannot open file: %w", err)
				}

				data, err := csv2float(f, column)
				f.Close() // Close immediately to avoid descriptor leaks

				if err != nil {
					return err
				}

				select {
				case resCh <- data:
				case <-ctx.Done():
					return ctx.Err()
				}
			}
			return nil
		})
	}

	// 3. Consumer: Consolidate results in a background goroutine
	consolidate := make([]float64, 0)
	doneConsolidating := make(chan struct{})
	go func() {
		for data := range resCh {
			consolidate = append(consolidate, data...)
		}
		close(doneConsolidating)
	}()

	// 4. Wait for all workers/producers to finish
	err := g.Wait()
	close(resCh) // Closing triggers the consumer to finish
	<-doneConsolidating

	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(out, opFunc(consolidate))
	return err
}
