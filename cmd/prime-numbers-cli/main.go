package main

// Example of use
// find_primes --file testfile.txt --timeout 10 --range  1:10 --range 200000:3000000 --range 400:500
// find_primes --file testfile.txt --timeout 1 --proc 2 --range 7:10000000 --range 7:1000 --range 7:18412784127 --range 7:1000jadhj1 --range 10:1 --range -1:1 --range 7:18412700 --unsafe

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/eragon-mdi/prime-numbers-cli/internal/config"
	"github.com/eragon-mdi/prime-numbers-cli/internal/format"
	internalmath "github.com/eragon-mdi/prime-numbers-cli/internal/math"
	"github.com/eragon-mdi/prime-numbers-cli/internal/metrics"
	"github.com/eragon-mdi/prime-numbers-cli/internal/setup"
	setupval "github.com/eragon-mdi/prime-numbers-cli/internal/setup/validate"
	"github.com/eragon-mdi/prime-numbers-cli/pkg/semaphore"
)

func main() {
	cfg := config.MustLoad(config.EnvPath)

	setup := setup.GetSetupFromArgs(cfg)

	validSetup, err := setupval.Validate(setup, cfg)
	if err != nil {
		if errors.Is(err, setupval.ErrNoValidRanges) {
			fmt.Println("[FATAL] No valid ranges")
			os.Exit(1)
		}
	}

	// correct flag NumCPU
	if validSetup.NumCPUInt() == cfg.Flags.Defaults.NumCPU {
		validSetup.NumCPU.Set(runtime.NumCPU())
	}

	fmt.Println(format.Fmt(&validSetup))

	if validSetup.UnsafeMode {
		warningUser(cfg)
	}

	outPut, closeFile, err := openFile(validSetup, cfg)
	if err != nil {
		fmt.Printf("[FATAL] Couldn't open/create file: %s\n", validSetup.OutFilePath)
		os.Exit(1)
	}
	defer func() {
		_ = closeFile()
	}()

	wg := &sync.WaitGroup{}
	dataCh := make(chan int)
	metrics := metrics.New()
	sem := semaphore.New(uint(validSetup.NumCPUInt()))

	timeStart := time.Now()
	ctx, cancel := ctxWithTimeout(validSetup.CalcTimeoutInt())
	defer cancel()

	for _, r := range validSetup.Ranges {
		if r.Right-r.Left >= cfg.Limits.MaxRangeSize && !validSetup.UnsafeMode {
			fmt.Printf("[WARN] Skipped (range = %d:%d) because very long range\n", r.Left, r.Right)
			continue
		}

		wg.Add(1)

		idx := r.Right - r.Left + 1
		metrics.RangeLen.Add(idx)

		go func() {
			defer wg.Done()

			// сама функция вычисления в обёртке c метриками
			calc := func() {
				metrics.CountStarted.Add(idx)

				calculatePrimesInRangeWithCtx(ctx, r.Left, r.Right, dataCh, metrics.CountFinished.Inc)
			}

			if err := sem.DoWithCtx(ctx, calc); err != nil {
				if errors.Is(err, semaphore.ErrNotStarted) {
					fmt.Printf("[WARN] Calculated (range = %d:%d) didn't start, cause: %s\n", r.Left, r.Right, err)
				} else {
					fmt.Printf("[WARN] %s\n", err.Error())
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(dataCh)
	}()

	chanReader(ctx, dataCh, func(v int) {
		_, err := outPut.Write(append([]byte(strconv.Itoa(v)), '\n'))
		if err != nil {
			fmt.Printf("[WARN]\tFailed write to file, value: %d; cause: %s", v, err.Error())
		} else {
			metrics.CoutFindedPrimaries.Inc()
		}
	})

	wg.Wait()
	fmt.Println(fmtFinished(timeStart, ctx.Err() == context.DeadlineExceeded))
	fmt.Println(format.Fmt(metrics))
}

// common functions for main()
// /
func chanReader[T any](ctx context.Context, ch <-chan T, do func(v T)) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-ch:
			if !ok {
				return
			}

			do(v)
		}
	}
}

func ctxWithTimeout(ttlSec int) (context.Context, context.CancelFunc) {
	if ttlSec <= 0 {
		return context.Background(), func() {}
	}

	return context.WithTimeout(context.Background(), time.Duration(ttlSec)*time.Second)
}

// /
func warningUser(cfg *config.Config) {
	fmt.Printf("\033[31m[WARNING] It seems u use '--%s' flag, so Unsafe mode is enabled! Memory and range checks are disabled.\033[0m",
		cfg.Flags.Names.UnsafeMode)
	fmt.Print("\nDo you want to continue? (y/N): ")

	var answer string
	_, _ = fmt.Scanln(&answer)
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer != "y" && answer != "yes" {
		fmt.Println("Aborted by user.")
		os.Exit(1)
	}
}

func openFile(setup setupval.ValidSetup, cfg *config.Config) (io.Writer, func() error, error) {
	if setup.OutFilePath == cfg.Flags.Defaults.OutputFilePath {
		return os.Stdout, func() error { return nil }, nil
	}

	f, err := os.OpenFile(setup.OutFilePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	return f, f.Close, err
}

// func semaphoreCapacity(numProc int, cfg *config.Config) uint {
// // 	if numProc == cfg.Flags.Defaults.NumCPU {
// // 		return uint(runtime.NumCPU())
// // 	}
// // 	return uint(numProc)
// // }

func fmtFinished(start time.Time, isTimeouted bool) string {
	log := "\n[FINISHED] Task is ready. No timeout."
	if isTimeouted {
		log = "\n[FINISHED] Timeout reason."
	}

	return fmt.Sprintf("%s Worked time: %f\n\n", log, time.Since(start).Seconds())
}

func calculatePrimesInRangeWithCtx(ctx context.Context, L, R int, dataCh chan<- int, anotherChecked func()) {
	writeNextPrimeToChanel := func(v int) bool {
		select {
		case <-ctx.Done():
			return false
		case dataCh <- v:
			return true
		}
	}

	internalmath.SegmentedSieve(L, R, writeNextPrimeToChanel, func() bool {
		return ctx.Err() != nil
	}, anotherChecked)
}
