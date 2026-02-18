# mygrep

## Запуск через Makefile

```bash
make local
make worker
make coordinator
```

## Запуск напрямую

Локально:
```bash
go run ./cmd/mygrep --mode local -p "ALPHA" -f sample.txt
```

Воркер:
```bash
MYGREP_WORKER_ADDR=:50051 go run ./cmd/mygrep --mode worker
```

Координатор:
```bash
MYGREP_WORKERS=localhost:50051 go run ./cmd/mygrep --mode coordinator -p "ALPHA" -f sample.txt
```

## Флаги

- `-p`, `--pattern` — шаблон
- `-f`, `--file` — входной файл (если не указан, читается stdin)
- `-i` — ignore case
- `-v` — invert match
- `-n` — номера строк
- `--mode` — `local|worker|coordinator`
- `--env` — путь к .env
- `--config` — путь к конфигу
