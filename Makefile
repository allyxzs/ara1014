# ARA 1014 Laboratório de Oceanos
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1014-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1014 demo

grafico:
	./bin/ara1014 grafico assets/grafico.svg

serve:
	./bin/ara1014 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1014 grafico /tmp/ara1014-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1014-grafico-check.svg
	./bin/ara1014 demo > /dev/null
	./bin/ara1014 simular exemplo/cenario.json > /dev/null

clean:
	rm -f bin/.ara1014-bin
