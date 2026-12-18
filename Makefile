.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1820-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1820 demo
grafico:
	./bin/ara1820 grafico assets/grafico.svg
serve:
	./bin/ara1820 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1820 grafico /tmp/ara1820-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1820-grafico-check.svg
	./bin/ara1820 demo > /dev/null
	./bin/ara1820 plan exemplo/hostels.json > /dev/null
clean:
	rm -f bin/.ara1820-bin
