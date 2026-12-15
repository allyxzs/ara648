package main

// ARA 648 — Sincronizador de Tarefas (CLI + servidor 127.0.0.1:6480).

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const ajuda = `ARA 648 — Sincronizador de Tarefas
Tarefas espelhadas entre aplicativos de produtividade, no quadro de cortiça local.

Uso:
  ara648 demo                          ensaio determinístico offline (3 apps fictícios)
  ara648 demo --json                   a mesma demo em JSON
  ara648 espelhar ARQ1 ARQ2 [...]      espelha exportações .json/.csv locais:
                                       colunas, conflitos e plano por app
                                       (fonte/esquema = nome do arquivo, ou o
                                       campo "esquema" dentro do JSON)
  ara648 espelhar --json ARQ1 [...]    o mesmo, em JSON
  ara648 exportar ESQUEMA ARQ1 [...]   CSV no vocabulário do esquema
                                       (trello|todoist|github|planilha|generico)
  ara648 serve [porta]                 quadro de cortiça em http://127.0.0.1:6480
  ara648 grafico [arquivo]             gráfico SVG da demo (padrão: assets/grafico.svg)
  ara648 --version                     mostra a versão
  ara648 help                          esta ajuda

Tudo local e offline: nenhum aplicativo é acessado e nenhuma
credencial é pedida. O plano diz o que criar/atualizar em cada app,
já traduzido para o vocabulário dele (inclusive o P1 do Todoist, que
é a prioridade máxima); aplicar é passo seu.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "--version", "version", "-v":
		fmt.Printf("ara648 %s\n", versao)
	case "demo":
		r := demoResultado()
		if len(args) > 1 && args[1] == "--json" {
			imprimirJSON(r)
		} else {
			fmt.Print(Relatorio(r))
		}
	case "espelhar":
		jsonSaida := false
		var arquivos []string
		for _, a := range args[1:] {
			if a == "--json" {
				jsonSaida = true
			} else {
				arquivos = append(arquivos, a)
			}
		}
		r, err := espelharArquivos(arquivos)
		if err != nil {
			falhar(err)
		}
		if jsonSaida {
			imprimirJSON(r)
		} else {
			fmt.Print(Relatorio(r))
		}
	case "exportar":
		if len(args) < 3 {
			falhar(fmt.Errorf("uso: exportar ESQUEMA ARQ1 [ARQ2 ...]"))
		}
		esquema := args[1]
		if _, ok := esquemas[dobrar(esquema)]; !ok {
			falhar(fmt.Errorf("esquema desconhecido %q (trello|todoist|github|planilha|generico)", esquema))
		}
		r, err := espelharArquivos(args[2:])
		if err != nil {
			falhar(err)
		}
		fmt.Print(ExportarCSV(r, esquema))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			var p int
			if _, err := fmt.Sscanf(args[1], "%d", &p); err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func imprimirJSON(r Resultado) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(r)
}

func espelharArquivos(arquivos []string) (Resultado, error) {
	if len(arquivos) == 0 {
		return Resultado{}, fmt.Errorf("informe ao menos um arquivo .json ou .csv (ex.: exemplo/trello.json exemplo/todoist.csv exemplo/github.json)")
	}
	var todas []Tarefa
	for _, caminho := range arquivos {
		dados, err := os.ReadFile(caminho)
		if err != nil {
			return Resultado{}, err
		}
		base := filepath.Base(caminho)
		fonte := strings.TrimSuffix(base, filepath.Ext(base))
		var tarefas []Tarefa
		if strings.HasSuffix(strings.ToLower(caminho), ".csv") {
			tarefas, err = ParseCSV(dados, fonte)
		} else {
			tarefas, err = ParseJSON(dados, fonte)
		}
		if err != nil {
			return Resultado{}, err
		}
		todas = append(todas, tarefas...)
	}
	return Espelhar(todas), nil
}
