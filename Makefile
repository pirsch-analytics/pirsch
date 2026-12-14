.PHONY: test deps fix lint referrer referrer_blacklist ua browser apple_private_relay

all: deps referrer referrer_blacklist ua browser apple_private_relay test

test:
	CGO_ENABLED=1 go test -cover -race -p 1 github.com/pirsch-analytics/pirsch/v7/pkg/...

deps:
	go get -u -t ./...
	go mod vendor
	go mod tidy

fix:
	go fix ./...
	go fmt ./...

lint:
	go vet ./...
	golangci-lint run ./...

referrer:
	go run scripts/update_referrer_list/update_referrer_list.go

referrer_blacklist:
	go run scripts/update_referrer_blacklist/update_referrer_blacklist.go

ua:
	go run scripts/update_ua_blacklist/update_ua_blacklist.go

browser:
	go run scripts/update_browser_blacklist/update_browser_blacklist.go

apple_private_relay:
	go run scripts/update_apple_private_relay/update_apple_private_relay.go
