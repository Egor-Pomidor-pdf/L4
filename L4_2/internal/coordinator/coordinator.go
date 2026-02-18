package coordinator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"mygrep/internal/grep"
	"mygrep/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	Workers       []string
	Timeout       time.Duration
	Retries       int
	ChunkMaxBytes int
	ChunkMaxLines int
}


type Coordinator struct {
	cfg     Config
	conns   []*grpc.ClientConn
	clients []proto.GrepServiceClient
}

func New(cfg Config) (*Coordinator, error) {
	if len(cfg.Workers) == 0 {
		return nil, errors.New("no workers configured")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 2 * time.Second
	}
	if cfg.Retries < 0 {
		cfg.Retries = 0
	}
	if cfg.ChunkMaxBytes <= 0 {
		cfg.ChunkMaxBytes = 64 * 1024
	}
	if cfg.ChunkMaxLines <= 0 {
		cfg.ChunkMaxLines = 1000
	}

	c := &Coordinator{cfg: cfg}
	for _, addr := range cfg.Workers {
		conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			c.Close()
			return nil, fmt.Errorf("dial worker %s: %w", addr, err)
		}
		c.conns = append(c.conns, conn)
		c.clients = append(c.clients, proto.NewGrepServiceClient(conn))
	}
	return c, nil
}

func (c *Coordinator) Close() {
	for _, conn := range c.conns {
		_ = conn.Close()
	}
}

type chunk struct {
	id   int64
	data string
}

type chunkResult struct {
	id     int64
	output string
	err    error
}

func (c *Coordinator) Process(ctx context.Context, r io.Reader, pattern string, flags grep.Flags, w io.Writer) error {
	chunks, err := chunkInput(r, c.cfg.ChunkMaxBytes, c.cfg.ChunkMaxLines)
	if err != nil {
		return err
	}
	if len(chunks) == 0 {
		return nil
	}

	results := make([]chunkResult, len(chunks))
	resCh := make(chan chunkResult, len(chunks))

	var wg sync.WaitGroup
	for _, ch := range chunks {
		wg.Add(1)
		go func(ch chunk) {
			defer wg.Done()
			resCh <- c.processChunk(ctx, ch, pattern, flags)
		}(ch)
	}

	go func() {
		wg.Wait()
		close(resCh)
	}()

	successes := 0
	for res := range resCh {
		if res.id >= 0 && int(res.id) < len(results) {
			results[res.id] = res
		}
		if res.err == nil {
			successes++
		}
	}

	quorum := len(chunks)/2 + 1
	if successes < quorum {
		return fmt.Errorf("quorum not reached: %d/%d successful", successes, quorum)
	}

	for _, res := range results {
		if res.err == nil && res.output != "" {
			if _, err := io.WriteString(w, res.output); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *Coordinator) processChunk(ctx context.Context, ch chunk, pattern string, flags grep.Flags) chunkResult {
	req := &proto.ProcessChunkRequest{
		Id:          ch.id,
		Chunk:       ch.data,
		Pattern:     pattern,
		IgnoreCase:  flags.IgnoreCase,
		InvertMatch: flags.Invert,
		LineNumbers: flags.LineNumbers,
	}

	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		client := c.clients[(int(ch.id)+attempt)%len(c.clients)]
		reqCtx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
		resp, err := client.ProcessChunk(reqCtx, req)
		cancel()

		if err == nil && resp != nil && resp.Error == "" {
			return chunkResult{id: ch.id, output: resp.Output}
		}
		if err == nil && resp != nil && resp.Error != "" {
			lastErr = errors.New(resp.Error)
		} else {
			lastErr = err
		}
	}

	if lastErr == nil {
		lastErr = errors.New("unknown worker error")
	}
	return chunkResult{id: ch.id, err: lastErr}
}

func chunkInput(r io.Reader, maxBytes, maxLines int) ([]chunk, error) {
	scanner := bufio.NewScanner(r)
	bufSize := maxBytes
	if bufSize < 64*1024 {
		bufSize = 64 * 1024
	}
	scanner.Buffer(make([]byte, 0, bufSize), bufSize*4)

	var chunks []chunk
	var lines []string
	currentBytes := 0
	lineNum := 0

	flush := func() {
		if len(lines) == 0 {
			return
		}
		chunks = append(chunks, chunk{id: int64(len(chunks)), data: strings.Join(lines, "\n")})
		lines = lines[:0]
		currentBytes = 0
	}

	for scanner.Scan() {
		lineNum++
		encoded := grep.EncodeLine(lineNum, scanner.Text())
		lineSize := len(encoded) + 1

		exceedsBytes := maxBytes > 0 && currentBytes+lineSize > maxBytes
		exceedsLines := maxLines > 0 && len(lines) >= maxLines
		if (exceedsBytes || exceedsLines) && len(lines) > 0 {
			flush()
		}

		lines = append(lines, encoded)
		currentBytes += lineSize
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	flush()
	return chunks, nil
}
