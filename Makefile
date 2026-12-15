.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara920-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara920 demo

grafico:
	./bin/ara920 grafico assets/grafico.svg

serve:
	./bin/ara920 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara920 grafico /tmp/ara920-grafico-check.svg
	diff assets/grafico.svg /tmp/ara920-grafico-check.svg
	./bin/ara920 demo > /dev/null

clean:
	rm -f bin/.ara920-bin
