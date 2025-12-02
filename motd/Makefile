.PHONY: run build

all: build

run:
	@IMAGE_ID=$$(docker build -q .); \
	docker run --rm $$IMAGE_ID; \
	docker rmi $$IMAGE_ID > /dev/null

build:
	go build cmd/motd.go
