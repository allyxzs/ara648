# ARA 648 — Sincronizador de Tarefas
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara648-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara648 demo

grafico:
	./bin/ara648 grafico assets/grafico.svg

serve:
	./bin/ara648 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara648 grafico /tmp/ara648-grafico-check.svg
	diff assets/grafico.svg /tmp/ara648-grafico-check.svg
	./bin/ara648 demo > /dev/null
	./bin/ara648 espelhar exemplo/trello.json exemplo/todoist.csv exemplo/github.json > /dev/null
	./bin/ara648 exportar todoist exemplo/trello.json exemplo/todoist.csv exemplo/github.json > /dev/null

clean:
	rm -f bin/.ara648-bin
