BINDIR=${CURDIR}/bin
PACKAGE=route256/cart

bindir:
	mkdir -p ${BINDIR}

build: bindir
	echo "build cart"

generate-test-cover:
	go test -count=2 -covermode=count -coverpkg=./internal/... -coverprofile=cover.out.tmp ./...
	grep -vE 'mock|config|generated|header|document|internal/pb' cover.out.tmp > cover.out
	go tool cover -html=cover.out

gogen:
	go generate ./internal/...

