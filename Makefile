.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1284-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1284 demo
grafico:
	./bin/ara1284 grafico assets/grafico.svg
serve:
	./bin/ara1284 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1284 grafico /tmp/ara1284-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1284-grafico-check.svg
	./bin/ara1284 demo > /dev/null
	./bin/ara1284 simulate exemplo/cenarios.json > /dev/null
clean:
	rm -f bin/.ara1284-bin
