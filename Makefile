.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1728-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1728 demo
grafico:
	./bin/ara1728 grafico assets/grafico.svg
serve:
	./bin/ara1728 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1728 grafico /tmp/ara1728-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1728-grafico-check.svg
	./bin/ara1728 demo > /dev/null
	./bin/ara1728 notebook exemplo/partida.json > /dev/null
clean:
	rm -f bin/.ara1728-bin
