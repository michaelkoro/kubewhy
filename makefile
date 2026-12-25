start:
	docker desktop start 
	k3d cluster create tests
	$(MAKE)  build

build:
	go mod tidy
	go build -o kubewhy ./cmd/kubewhy	

rebuild:
	$(MAKE) clear
	$(MAKE) build

clear:
	rm -rf ./kubewhy

test:
	go test -v -tags integration ./tests/integration/... -timeout 5m
	$(MAKE) clear

test_pods:
	go test -v -tags integration ./tests/integration/pod/... -timeout 5m
	$(MAKE) clear

test_services:
	go test -v -tags integration ./tests/integration/svc/... -timeout 5m
	$(MAKE) clear

kill:
	$(MAKE) clear
	k3d cluster delete tests
	docker desktop stop