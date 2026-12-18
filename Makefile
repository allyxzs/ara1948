.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1948-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1948 demo
grafico:
	./bin/ara1948 grafico assets/grafico.svg
serve:
	./bin/ara1948 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1948 grafico /tmp/ara1948-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1948-grafico-check.svg
	./bin/ara1948 demo > /dev/null
	./bin/ara1948 bundle exemplo/bundle.json > /dev/null
clean:
	rm -f bin/.ara1948-bin
