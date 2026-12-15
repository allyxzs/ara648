package main

import (
	"strings"
	"testing"
)

func TestDemoValoresConferidos(t *testing.T) {
	r := demoResultado()
	if r.Entradas != 8 || r.Total != 5 || r.Duplicadas != 3 {
		t.Fatalf("entradas/total/duplicadas = %d/%d/%d, esperado 8/5/3", r.Entradas, r.Total, r.Duplicadas)
	}
	if len(r.Fontes) != 3 || len(r.Conflitos) != 2 || len(r.Plano) != 15 {
		t.Fatalf("fontes/conflitos/plano = %d/%d/%d, esperado 3/2/15", len(r.Fontes), len(r.Conflitos), len(r.Plano))
	}
	if r.PorStatus["a_fazer"] != 2 || r.PorStatus["fazendo"] != 1 || r.PorStatus["feito"] != 2 {
		t.Fatalf("por_status = %v, esperado a_fazer 2, fazendo 1, feito 2", r.PorStatus)
	}
	criar, atualizar, igual := 0, 0, 0
	for _, p := range r.Plano {
		switch {
		case strings.HasPrefix(p, "criar"):
			criar++
		case strings.HasPrefix(p, "atualizar"):
			atualizar++
		default:
			igual++
		}
	}
	if criar != 7 || atualizar != 3 || igual != 5 {
		t.Fatalf("plano criar/atualizar/igual = %d/%d/%d, esperado 7/3/5", criar, atualizar, igual)
	}
}

func TestMapeamentoEsquemas(t *testing.T) {
	// P1 do Todoist é a prioridade máxima; priority: high do GitHub é alta.
	if p, _ := canonPrioridade("P1"); p != "urgente" {
		t.Fatalf("P1 -> %s", p)
	}
	if p, _ := canonPrioridade("P4"); p != "baixa" {
		t.Fatalf("P4 -> %s", p)
	}
	if p, _ := canonPrioridade("priority: high"); p != "alta" {
		t.Fatalf("priority: high -> %s", p)
	}
	if s, _ := canonStatus("in progress"); s != "fazendo" {
		t.Fatalf("in progress -> %s", s)
	}
	if s, _ := canonStatus("Concluída"); s != "feito" {
		t.Fatalf("Concluída -> %s", s)
	}
	if _, err := canonStatus("voando"); err == nil {
		t.Fatal("status desconhecido deveria dar erro")
	}
}

func TestPrazosPorEsquema(t *testing.T) {
	// GitHub escreve mm/dd; Todoist/planilha, dd/mm; Trello, ISO.
	if p, _ := canonPrazo("12/18/2026", "github"); p != "2026-12-18" {
		t.Fatalf("github 12/18/2026 -> %s", p)
	}
	if p, _ := canonPrazo("18/12/2026", "todoist"); p != "2026-12-18" {
		t.Fatalf("todoist 18/12/2026 -> %s", p)
	}
	if p := formatarPrazo("2026-12-18", "github"); p != "12/18/2026" {
		t.Fatalf("formatar github -> %s", p)
	}
	if _, err := canonPrazo("amanhã", "trello"); err == nil {
		t.Fatal("prazo inválido deveria dar erro")
	}
}

func TestResolucaoDeConflitosDaDemo(t *testing.T) {
	r := demoResultado()
	porTitulo := map[string]Espelhada{}
	for _, tarefa := range r.Tarefas {
		porTitulo[tarefa.Titulo] = tarefa
	}
	revisar := porTitulo["Revisar proposta comercial"]
	if revisar.Status != "fazendo" || revisar.Prioridade != "urgente" || revisar.Prazo != "2026-12-18" {
		t.Fatalf("revisar = %+v", revisar)
	}
	if len(revisar.Fontes) != 3 {
		t.Fatalf("revisar fontes = %v", revisar.Fontes)
	}
	// Status divergente: vale a cópia mais recente (todoist, concluída).
	enviar := porTitulo["Enviar relatório mensal"]
	if enviar.Status != "feito" {
		t.Fatalf("enviar status = %s, esperado feito", enviar.Status)
	}
	juntos := strings.Join(r.Conflitos, "\n")
	if !strings.Contains(juntos, "prioridade divergente em 'Revisar proposta comercial'") {
		t.Fatalf("conflitos = %v", r.Conflitos)
	}
	if !strings.Contains(juntos, "status divergente em 'Enviar relatório mensal'") {
		t.Fatalf("conflitos = %v", r.Conflitos)
	}
}

func TestPlanoTraduzidoParaCadaApp(t *testing.T) {
	r := demoResultado()
	plano := strings.Join(r.Plano, "\n")
	// Atualizar no Trello usa o vocabulário dele; criar no Todoist usa P1.
	if !strings.Contains(plano, `atualizar 'Enviar relatório mensal' em trello (status "A fazer" → "Feito")`) {
		t.Fatalf("plano sem tradução trello:\n%s", plano)
	}
	if !strings.Contains(plano, `criar 'Corrigir login mobile' em todoist (status "pendente", prioridade "P1", prazo 17/12/2026)`) {
		t.Fatalf("plano sem tradução todoist:\n%s", plano)
	}
	if !strings.Contains(plano, `atualizar 'Revisar proposta comercial' em github (prioridade "priority: high" → "priority: urgent")`) {
		t.Fatalf("plano sem tradução github:\n%s", plano)
	}
}

func TestExportarCSVNoEsquema(t *testing.T) {
	csvTodoist := ExportarCSV(demoResultado(), "todoist")
	linhas := strings.Split(strings.TrimSpace(csvTodoist), "\n")
	if linhas[0] != "titulo,status,prioridade,prazo,projeto,responsavel" {
		t.Fatalf("cabeçalho = %s", linhas[0])
	}
	if len(linhas) != 6 {
		t.Fatalf("linhas = %d, esperado 6 (cabeçalho + 5)", len(linhas))
	}
	if !strings.Contains(csvTodoist, "Corrigir login mobile,pendente,P1,17/12/2026,Produto,Elisa") {
		t.Fatalf("csv todoist:\n%s", csvTodoist)
	}
}

func TestErrosDescritivos(t *testing.T) {
	if _, err := ParseJSON([]byte("{quebrado"), "x"); err == nil {
		t.Fatal("JSON quebrado deveria dar erro")
	}
	if _, err := ParseCSV([]byte("titulo,status\nSem status válido,voando\n"), "planilha"); err == nil ||
		!strings.Contains(err.Error(), "status desconhecido") {
		t.Fatalf("erro esperado de status, veio %v", err)
	}
	if _, err := ParseSecoes("=== fonte: trello (json)\n{\"tarefas\":[]}"); err == nil {
		t.Fatal("lista vazia deveria dar erro")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := graficoSVG()
	if g != graficoSVG() {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(g, "8 entradas de 3 apps") || !strings.Contains(g, "5 tarefas espelhadas") {
		t.Fatalf("gráfico sem valores da demo:\n%s", g)
	}
}
