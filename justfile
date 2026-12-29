build:
  # overwrite the version based on build-tag release.
  @go build -ldflags="-X 'github.com/IAmRiteshKoushik/foam/cli.Version=$(git describe --tags)'" -o foam main.go

install:
  go install ./...

test:
  go test ./...
