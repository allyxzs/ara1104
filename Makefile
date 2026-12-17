.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1104-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1104 demo
grafico:
	./bin/ara1104 grafico assets/grafico.svg
serve:
	./bin/ara1104 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1104 grafico /tmp/ara1104-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1104-grafico-check.svg
	./bin/ara1104 demo > /dev/null
	./bin/ara1104 plan exemplo/plano.json > /dev/null
clean:
	rm -f bin/.ara1104-bin
