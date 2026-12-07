build:
	docker desktop start 
	k3d cluster create tests
	go mod tidy
	go build -o kubewhy ./cmd/kubewhy

test:
	go test -v -tags integration ./tests/integration/... -timeout 5m

kill:
	k3d cluster delete tests
	rm -rf kubewhy
	docker desktop stop