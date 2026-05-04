.PHONY: all build test clean run-hello run-count run-factorial run-arrays run-class repl

all: build

build:
	go build -o bin/shanty ./cmd/shanty

test:
	go test ./...

clean:
	rm -rf bin

run-hello: build
	./bin/shanty run examples/hello.shanty

run-count: build
	./bin/shanty run examples/count.shanty

run-factorial: build
	./bin/shanty run examples/factorial.shanty

run-arrays: build
	./bin/shanty run examples/arrays.shanty

run-class: build
	./bin/shanty run examples/pirate_class.shanty

repl: build
	./bin/shanty repl
