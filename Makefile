run:
	mkdir -p tmp
	go build -o find_primes ./cmd/prime-numbers-cli/main.go
	./find_primes --file ./tmp/testfile.txt --timeout 1 --proc 2 --range 7:10000000 --unsafe
	rm find_primes

lint:
	golangci-lint run ./...


#./find_primes --file testfile.txt --timeout 10 --range  1:10 --range 200000:30000000 --range 400:500
#./find_primes --file testfile.txt --timeout 1 --proc 2 --range 7:10000000 --range 7:1000 --range 7:18412784127 --range 7:1000jadhj1 --range 10:1 --range -1:1 --range 7:18412700
#./find_primes --file testfile.txt --timeout 1 --proc 2 --range 7:10000000 --range 7:1000 --range 7:18412784127 --range 7:1000jadhj1 --range 10:1 --range -1:1 --range 7:18412700 --unsafe