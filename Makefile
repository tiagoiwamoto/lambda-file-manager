BINARY=bootstrap
ZIP=function.zip

.PHONY: build zip clean tidy

build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $(BINARY) -ldflags="-s -w" .

zip: build
	zip $(ZIP) $(BINARY)

clean:
	rm -f $(BINARY) $(ZIP)

tidy:
	go mod tidy
