set dotenv-load

@run:
    docker-compose up -d
    pnpm outdated --json
    air \
        --build.delay "100" \
        --build.exclude_dir "./static/" \
        --build.include_ext "go,ts,.env" \
        --build.cmd " \
            pnpm vite build; \
            just format; \
            go build -o ./tmp/main ./cmd/main/main.go; \
        "

@format:
    # pg_format ./**/*.sql -i
    gofmt -w .
    golangci-lint run

@snippet:
    go run ./cmd/snippet/main.go

@goose command optional1="" optional2="":
    GOOSE_DRIVER="postgres" GOOSE_DBSTRING="$DATABASE_URL" GOOSE_MIGRATION_DIR="./internal/provider/db/migrations/" goose {{command}} {{optional1}} {{optional2}}
