package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"mygrep/internal/config"
	"mygrep/internal/coordinator"
	"mygrep/internal/grep"
	"mygrep/internal/worker"
)

func main() {
	pattern := flag.String("p", "", "pattern")
	flag.StringVar(pattern, "pattern", "", "pattern")

	filePath := flag.String("f", "", "input file path")
	flag.StringVar(filePath, "file", "", "input file path")
	
	mode := flag.String("mode", "local", "mode: local|worker|coordinator")
	ignoreCase := flag.Bool("i", false, "ignore case")
	invert := flag.Bool("v", false, "invert match")


	lineNums := flag.Bool("n", false, "print line numbers")
	envPath := flag.String("env", "", "path to .env")
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	cfg, err := config.NewConfig(*envPath, *configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load env: %v\n", err)
		os.Exit(1)
	}

	flags := grep.Flags{
		IgnoreCase:  *ignoreCase,
		Invert:      *invert,
		LineNumbers: *lineNums}

	switch *mode {
	case "local":
		var input io.Reader = os.Stdin
		var file *os.File
		if strings.TrimSpace(*filePath) != "" {
			file, err = os.Open(*filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open input: %v\n", err)
				os.Exit(1)
			}
			defer file.Close()
			input = file
		}
		if err := runLocal(input, *pattern, flags); err != nil {
			fmt.Fprintf(os.Stderr, "local: %v\n", err)
			os.Exit(1)
		}
	case "coordinator":
		var input io.Reader = os.Stdin
		var file *os.File
		if strings.TrimSpace(*filePath) != "" {
			file, err = os.Open(*filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "open input: %v\n", err)
				os.Exit(1)
			}
			defer file.Close()
			input = file
		}
		if err := runCoordinator(cfg, input, *pattern, flags); err != nil {
			fmt.Fprintf(os.Stderr, "coordinator: %v\n", err)
			os.Exit(1)
		}
	case "worker":
		if err := runWorker(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "worker: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s\n", *mode)
		os.Exit(1)
	}
}

func runLocal(r io.Reader, pattern string, flags grep.Flags) error {
	re, err := grep.Compile(pattern, flags.IgnoreCase)
	if err != nil {
		return err
	}
	lines, err := readLines(r)
	if err != nil {
		return err
	}
	output := grep.FilterLines(lines, re, flags)
	_, err = io.WriteString(os.Stdout, output)
	return err
}

func runCoordinator(cfg *config.Config, r io.Reader, pattern string, flags grep.Flags) error {
	if _, err := grep.Compile(pattern, flags.IgnoreCase); err != nil {
		return err
	}

	coordCfg := coordinator.Config{
		Workers:       cfg.Workers,
		Timeout:       cfg.CoordinatorTimeout,
		Retries:       cfg.CoordinatorRetries,
		ChunkMaxBytes: cfg.ChunkMaxBytes,
		ChunkMaxLines: cfg.ChunkMaxLines,
	}

	coord, err := coordinator.New(coordCfg)
	if err != nil {
		return err
	}
	defer coord.Close()

	return coord.Process(context.Background(), r, pattern, flags, os.Stdout)
}

func runWorker(cfg *config.Config) error {
	return worker.Run(cfg.WorkerAddr, cfg.WorkerPoolSize)
}

func readLines(r io.Reader) ([]grep.Line, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	lines := make([]grep.Line, 0, 128)
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		lines = append(lines, grep.Line{Num: lineNum, Text: scanner.Text()})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}
