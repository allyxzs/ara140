.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara140-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara140 demo

grafico:
	./bin/ara140 grafico assets/grafico.svg

serve:
	./bin/ara140 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara140 grafico /tmp/ara140-grafico-check.svg
	diff assets/grafico.svg /tmp/ara140-grafico-check.svg
	./bin/ara140 demo > /dev/null
	./bin/ara140 comparar exemplo/planeta.json > /dev/null

clean:
	rm -f bin/.ara140-bin
