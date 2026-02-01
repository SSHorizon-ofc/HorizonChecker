build:
	go build -o horizon cmd/horizon/main.go

run:
	go run cmd/horizon/main.go

clean:
	rm -f horizon
