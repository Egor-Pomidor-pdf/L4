package config

import (
	"fmt"
	"runtime"
	"time"

	wbfconfig "github.com/wb-go/wbf/config"
)

const (
	defaultCoordinatorTimeout = 2 * time.Second
	defaultCoordinatorRetries = 1
	defaultChunkMaxBytes      = 64 * 1024
	defaultChunkMaxLines      = 1000
	defaultWorkerAddr         = ":50051"
)

type Config struct {
	Workers            []string
	CoordinatorTimeout time.Duration
	CoordinatorRetries int
	ChunkMaxBytes      int
	ChunkMaxLines      int
	WorkerAddr         string
	WorkerPoolSize     int
}

func NewConfig(envFilePath, configFilePath string) (*Config, error) {
	myConfig := &Config{}

	cfg := wbfconfig.New()
	if envFilePath != "" {
		if err := cfg.LoadEnvFiles(envFilePath); err != nil {
			return nil, fmt.Errorf("failed to load .env file: %w", err)
		}
	}
	cfg.EnableEnv("")

	if configFilePath != "" {
		if err := cfg.LoadConfigFiles(configFilePath); err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
	}

	myConfig.Workers = cfg.GetStringSlice("MYGREP_WORKERS")

	timeoutMs := cfg.GetInt("MYGREP_COORDINATOR_TIMEOUT_MS")
	if timeoutMs <= 0 {
		timeoutMs = int(defaultCoordinatorTimeout / time.Millisecond)
	}
	myConfig.CoordinatorTimeout = time.Duration(timeoutMs) * time.Millisecond

	myConfig.CoordinatorRetries = cfg.GetInt("MYGREP_COORDINATOR_RETRIES")
	if myConfig.CoordinatorRetries == 0 {
		myConfig.CoordinatorRetries = defaultCoordinatorRetries
	}

	myConfig.ChunkMaxBytes = cfg.GetInt("MYGREP_CHUNK_MAX_BYTES")
	if myConfig.ChunkMaxBytes == 0 {
		myConfig.ChunkMaxBytes = defaultChunkMaxBytes
	}

	myConfig.ChunkMaxLines = cfg.GetInt("MYGREP_CHUNK_MAX_LINES")
	if myConfig.ChunkMaxLines == 0 {
		myConfig.ChunkMaxLines = defaultChunkMaxLines
	}

	myConfig.WorkerAddr = cfg.GetString("MYGREP_WORKER_ADDR")
	if myConfig.WorkerAddr == "" {
		myConfig.WorkerAddr = defaultWorkerAddr
	}

	myConfig.WorkerPoolSize = cfg.GetInt("MYGREP_WORKER_POOL_SIZE")
	if myConfig.WorkerPoolSize == 0 {
		myConfig.WorkerPoolSize = runtime.NumCPU()
	}

	return myConfig, nil
}
