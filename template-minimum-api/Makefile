OS              = linux
ARCH            = amd64
GO              = go
ARTIFACT_BINARY = program-name

.PHONY: all tidy swag run update-snap-core update-snap-core-local

all: build

build: swag tidy
	GOOS=${OS} GOARCH=${ARCH} CGO_ENABLED=0 ${GO} build -v -buildvcs=false -o ${ARTIFACT_BINARY} .

tidy:
	${GO} mod tidy

swag:
	swag init -g ./main.go --markdownFiles swagger-markdown --parseDependency true

run: tidy swag
	${GO} run -v .
