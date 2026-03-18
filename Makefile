BINARY := uptime-analyzer
MODULE := github.com/Amin-MAG/uptime-kuma-analyzer

.PHONY: build run clean tidy docker

build:
	go build -o $(BINARY) .

run: build
	./$(BINARY) summary

clean:
	rm -f $(BINARY)

tidy:
	go mod tidy

docker:
	docker build -t $(BINARY) .
