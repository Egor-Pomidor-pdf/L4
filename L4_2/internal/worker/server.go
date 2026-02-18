package worker

import (
	"context"
	"regexp"
	"runtime"
	"strings"
	"sync"

	"mygrep/internal/grep"
	"mygrep/proto"
)

type Server struct {
	proto.UnimplementedGrepServiceServer
	poolSize int
}

func NewServer(poolSize int) *Server {
	if poolSize <= 0 {
		poolSize = runtime.NumCPU()
	}
	return &Server{poolSize: poolSize}
}

func (s *Server) ProcessChunk(ctx context.Context, req *proto.ProcessChunkRequest) (*proto.ProcessChunkResponse, error) {
	re, err := grep.Compile(req.Pattern, req.IgnoreCase)
	if err != nil {
		return &proto.ProcessChunkResponse{Id: req.Id, Error: err.Error()}, nil
	}

	flags := grep.Flags{
		IgnoreCase:  req.IgnoreCase,
		Invert:      req.InvertMatch,
		LineNumbers: req.LineNumbers,
	}

	lines := decodeChunk(req.Chunk)
	output := filterChunk(lines, re, flags, s.poolSize)

	return &proto.ProcessChunkResponse{Id: req.Id, Output: output}, nil
}

type lineOut struct {
	ok   bool
	text string
}

type lineJob struct {
	idx  int
	line grep.Line
}

func filterChunk(lines []grep.Line, re *regexp.Regexp, flags grep.Flags, poolSize int) string {
	if len(lines) == 0 {
		return ""
	}
	if poolSize <= 0 {
		poolSize = 1
	}

	jobs := make(chan lineJob)
	results := make(chan struct {
		idx int
		out lineOut
	})

	var wg sync.WaitGroup
	for i := 0; i < poolSize; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if grep.Match(re, job.line.Text, flags.Invert) {
					results <- struct {
						idx int
						out lineOut
					}{
						idx: job.idx,
						out: lineOut{ok: true, text: grep.Format(job.line.Text, job.line.Num, flags.LineNumbers)},
					}
				} else {
					results <- struct {
						idx int
						out lineOut
					}{idx: job.idx, out: lineOut{ok: false}}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	go func() {
		for idx, line := range lines {
			jobs <- lineJob{idx: idx, line: line}
		}
		close(jobs)
	}()

	outs := make([]lineOut, len(lines))
	for res := range results {
		outs[res.idx] = res.out
	}

	var b strings.Builder
	for _, out := range outs {
		if out.ok {
			b.WriteString(out.text)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func decodeChunk(chunk string) []grep.Line {
	parts := strings.Split(chunk, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	lines := make([]grep.Line, 0, len(parts))
	for idx, raw := range parts {
		num, text := grep.DecodeLine(raw)
		if num == 0 {
			num = idx + 1
		}
		lines = append(lines, grep.Line{Num: num, Text: text})
	}
	return lines
}
