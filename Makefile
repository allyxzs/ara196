.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara196-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara196 demo

grafico:
	./bin/ara196 grafico assets/grafico.svg

serve:
	./bin/ara196 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara196 grafico /tmp/ara196-grafico-check.svg
	diff assets/grafico.svg /tmp/ara196-grafico-check.svg
	./bin/ara196 demo > /dev/null
	./bin/ara196 estimar exemplo/pedido.json > /dev/null

clean:
	rm -f bin/.ara196-bin
