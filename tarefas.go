package main

// Núcleo do ARA 648: lê tarefas exportadas de aplicativos locais
// (JSON/CSV), traduz status/prioridade/prazo de cada esquema para um
// vocabulário canônico, deduplica a mesma tarefa espelhada em vários
// apps, aponta conflitos e monta o plano de espelho — o que
// criar/atualizar em cada app, já traduzido de volta para o
// vocabulário dele. Tudo local e offline: nenhum app é acessado e
// nenhuma credencial é pedida; aplicar o plano é passo do usuário.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const versao = "1.0.0"
const portaPadrao = 6480

// Data de referência fixa da demo (determinística, offline).
const dataReferencia = "2026-12-15"

// Status canônicos, em ordem de avanço.
var statusCanonicos = []string{"a_fazer", "fazendo", "feito", "cancelado"}

// Prioridades canônicas, da menor para a maior.
var prioridadesCanonicas = []string{"baixa", "media", "alta", "urgente"}

type Tarefa struct {
	Titulo      string `json:"titulo"`
	Status      string `json:"status"`
	Prioridade  string `json:"prioridade"`
	Prazo       string `json:"prazo,omitempty"` // AAAA-MM-DD
	Projeto     string `json:"projeto,omitempty"`
	Responsavel string `json:"responsavel,omitempty"`
	Fonte       string `json:"fonte"`
	Esquema     string `json:"esquema"`
	Atualizado  string `json:"atualizado,omitempty"`
}

type Espelhada struct {
	Titulo      string   `json:"titulo"`
	Status      string   `json:"status"`
	Prioridade  string   `json:"prioridade"`
	Prazo       string   `json:"prazo,omitempty"`
	Projeto     string   `json:"projeto,omitempty"`
	Responsavel string   `json:"responsavel,omitempty"`
	Fontes      []string `json:"fontes"`
}

type Resultado struct {
	OK             bool           `json:"ok"`
	Agente         string         `json:"agente"`
	DataReferencia string         `json:"data_referencia"`
	Entradas       int            `json:"entradas"`
	Fontes         []string       `json:"fontes"`
	Total          int            `json:"total"`
	Duplicadas     int            `json:"duplicadas_fundidas"`
	PorStatus      map[string]int `json:"por_status"`
	Tarefas        []Espelhada    `json:"tarefas"`
	Conflitos      []string       `json:"conflitos"`
	Plano          []string       `json:"plano"`
}

// Esquema é o vocabulário de um aplicativo: como ele escreve status,
// prioridade e prazo. O plano traduz de volta para cá.
type Esquema struct {
	Status       map[string]string // canônico -> rótulo do app
	Prioridade   map[string]string
	FormatoPrazo string // layout Go preferido ao ler/escrever
}

var esquemas = map[string]Esquema{
	"trello": {
		Status:       map[string]string{"a_fazer": "A fazer", "fazendo": "Fazendo", "feito": "Feito", "cancelado": "Cancelado"},
		Prioridade:   map[string]string{"baixa": "baixa", "media": "média", "alta": "alta", "urgente": "urgente"},
		FormatoPrazo: "2006-01-02",
	},
	"todoist": {
		// No Todoist, P1 é a prioridade MÁXIMA — o espelho inverte.
		Status:       map[string]string{"a_fazer": "pendente", "fazendo": "pendente", "feito": "concluída", "cancelado": "cancelada"},
		Prioridade:   map[string]string{"baixa": "P4", "media": "P3", "alta": "P2", "urgente": "P1"},
		FormatoPrazo: "02/01/2006",
	},
	"github": {
		Status:       map[string]string{"a_fazer": "open", "fazendo": "in progress", "feito": "closed", "cancelado": "closed"},
		Prioridade:   map[string]string{"baixa": "priority: low", "media": "priority: medium", "alta": "priority: high", "urgente": "priority: urgent"},
		FormatoPrazo: "01/02/2006", // mm/dd/aaaa
	},
	"planilha": {
		Status:       map[string]string{"a_fazer": "pendente", "fazendo": "em andamento", "feito": "concluído", "cancelado": "cancelado"},
		Prioridade:   map[string]string{"baixa": "baixa", "media": "média", "alta": "alta", "urgente": "urgente"},
		FormatoPrazo: "02/01/2006",
	},
	"generico": {
		Status:       map[string]string{"a_fazer": "a_fazer", "fazendo": "fazendo", "feito": "feito", "cancelado": "cancelado"},
		Prioridade:   map[string]string{"baixa": "baixa", "media": "media", "alta": "alta", "urgente": "urgente"},
		FormatoPrazo: "2006-01-02",
	},
}

func esquemaDe(nome string) Esquema {
	if e, ok := esquemas[dobrar(nome)]; ok {
		return e
	}
	return esquemas["generico"]
}

// dobrar: minúsculas, sem acento, espaços colapsados.
func dobrar(s string) string {
	var b strings.Builder
	ultimoEspaco := true
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î', 'ï':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'ñ':
			r = 'n'
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			ultimoEspaco = false
		} else if !ultimoEspaco {
			b.WriteByte(' ')
			ultimoEspaco = true
		}
	}
	return strings.TrimSpace(b.String())
}

var sinonimosStatus = map[string]string{
	"a fazer": "a_fazer", "todo": "a_fazer", "to do": "a_fazer", "backlog": "a_fazer",
	"pendente": "a_fazer", "open": "a_fazer", "aberta": "a_fazer", "aberto": "a_fazer",
	"a_fazer": "a_fazer", "nova": "a_fazer",
	"fazendo": "fazendo", "doing": "fazendo", "in progress": "fazendo",
	"em andamento": "fazendo", "wip": "fazendo", "em progresso": "fazendo",
	"feito": "feito", "done": "feito", "concluido": "feito", "concluida": "feito",
	"closed": "feito", "fechada": "feito", "completa": "feito", "completed": "feito",
	"cancelado": "cancelado", "cancelada": "cancelado", "canceled": "cancelado",
	"cancelled": "cancelado",
}

func canonStatus(bruto string) (string, error) {
	if s, ok := sinonimosStatus[dobrar(bruto)]; ok {
		return s, nil
	}
	if s, ok := sinonimosStatus[strings.ToLower(strings.TrimSpace(bruto))]; ok {
		return s, nil
	}
	return "", fmt.Errorf("status desconhecido %q (conhecidos: a fazer/fazendo/feito/cancelado e sinônimos)", bruto)
}

var sinonimosPrioridade = map[string]string{
	"baixa": "baixa", "low": "baixa", "priority low": "baixa", "p4": "baixa",
	"media": "media", "medium": "media", "normal": "media", "priority medium": "media", "p3": "media",
	"alta": "alta", "high": "alta", "priority high": "alta", "p2": "alta",
	"urgente": "urgente", "urgent": "urgente", "critica": "urgente",
	"priority urgent": "urgente", "p1": "urgente", "p0": "urgente",
}

func canonPrioridade(bruto string) (string, error) {
	limpo := dobrar(strings.ReplaceAll(bruto, ":", " "))
	if p, ok := sinonimosPrioridade[limpo]; ok {
		return p, nil
	}
	return "", fmt.Errorf("prioridade desconhecida %q (conhecidas: baixa/média/alta/urgente, P1–P4, priority: …)", bruto)
}

func canonPrazo(bruto, esquema string) (string, error) {
	bruto = strings.TrimSpace(bruto)
	if bruto == "" {
		return "", nil
	}
	formatos := []string{esquemaDe(esquema).FormatoPrazo, "2006-01-02", "02/01/2006", "01/02/2006"}
	vistos := map[string]bool{}
	for _, f := range formatos {
		if vistos[f] {
			continue
		}
		vistos[f] = true
		if t, err := time.Parse(f, bruto); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", fmt.Errorf("prazo %q não reconhecido (use AAAA-MM-DD ou DD/MM/AAAA)", bruto)
}

func formatarPrazo(canonico, esquema string) string {
	if canonico == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", canonico)
	if err != nil {
		return canonico
	}
	return t.Format(esquemaDe(esquema).FormatoPrazo)
}

func textoDe(m map[string]any, chaves ...string) string {
	for _, chave := range chaves {
		if v, ok := m[chave]; ok {
			switch valor := v.(type) {
			case string:
				if strings.TrimSpace(valor) != "" {
					return strings.TrimSpace(valor)
				}
			case float64:
				return strconv.FormatFloat(valor, 'f', -1, 64)
			case bool:
				if valor {
					return "feito"
				}
				return "a fazer"
			}
		}
	}
	return ""
}

func montarTarefa(bruta map[string]any, fonte, esquema string) (Tarefa, error) {
	titulo := textoDe(bruta, "titulo", "title", "nome", "name", "tarefa")
	if titulo == "" {
		return Tarefa{}, fmt.Errorf("tarefa sem título na fonte %s", fonte)
	}
	statusBruto := textoDe(bruta, "status", "estado", "coluna", "state")
	if statusBruto == "" {
		statusBruto = "a fazer"
	}
	status, err := canonStatus(statusBruto)
	if err != nil {
		return Tarefa{}, fmt.Errorf("%s (%s): %w", titulo, fonte, err)
	}
	prioridadeBruta := textoDe(bruta, "prioridade", "priority", "prio")
	prioridade := "media"
	if prioridadeBruta != "" {
		prioridade, err = canonPrioridade(prioridadeBruta)
		if err != nil {
			return Tarefa{}, fmt.Errorf("%s (%s): %w", titulo, fonte, err)
		}
	}
	prazo, err := canonPrazo(textoDe(bruta, "prazo", "due", "vencimento", "data", "deadline"), esquema)
	if err != nil {
		return Tarefa{}, fmt.Errorf("%s (%s): %w", titulo, fonte, err)
	}
	return Tarefa{
		Titulo:      titulo,
		Status:      status,
		Prioridade:  prioridade,
		Prazo:       prazo,
		Projeto:     textoDe(bruta, "projeto", "project", "lista", "list", "quadro"),
		Responsavel: textoDe(bruta, "responsavel", "assignee", "dono", "owner"),
		Fonte:       fonte,
		Esquema:     esquema,
		Atualizado:  textoDe(bruta, "atualizado", "updated", "modificado"),
	}, nil
}

// ParseJSON lê {"fonte":"trello","esquema":"trello","tarefas":[...]} ou
// uma lista pura de tarefas (fonte/esquema vêm do nome do arquivo).
func ParseJSON(dados []byte, fontePadrao string) ([]Tarefa, error) {
	var envelope struct {
		Fonte   string           `json:"fonte"`
		Esquema string           `json:"esquema"`
		Tarefas []map[string]any `json:"tarefas"`
	}
	fonte, esquema := fontePadrao, fontePadrao
	var brutas []map[string]any
	if err := json.Unmarshal(dados, &envelope); err == nil && envelope.Tarefas != nil {
		brutas = envelope.Tarefas
		if envelope.Fonte != "" {
			fonte = envelope.Fonte
		}
		if envelope.Esquema != "" {
			esquema = envelope.Esquema
		} else {
			esquema = fonte
		}
	} else if err := json.Unmarshal(dados, &brutas); err != nil {
		return nil, fmt.Errorf("JSON inválido na fonte %s: %v", fontePadrao, err)
	}
	if len(brutas) == 0 {
		return nil, fmt.Errorf("nenhuma tarefa no JSON da fonte %s", fonte)
	}
	tarefas := make([]Tarefa, 0, len(brutas))
	for _, bruta := range brutas {
		t, err := montarTarefa(bruta, fonte, esquema)
		if err != nil {
			return nil, err
		}
		tarefas = append(tarefas, t)
	}
	return tarefas, nil
}

// ParseCSV lê CSV com cabeçalho (titulo,status,prioridade,prazo,
// projeto,responsavel,atualizado; sinônimos em inglês também).
func ParseCSV(dados []byte, fonte string) ([]Tarefa, error) {
	leitor := csv.NewReader(strings.NewReader(string(dados)))
	leitor.TrimLeadingSpace = true
	registros, err := leitor.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido na fonte %s: %v", fonte, err)
	}
	if len(registros) < 2 {
		return nil, fmt.Errorf("CSV da fonte %s sem linhas de tarefa", fonte)
	}
	cabecalho := make([]string, len(registros[0]))
	for i, c := range registros[0] {
		cabecalho[i] = strings.ReplaceAll(dobrar(c), " ", "")
	}
	var tarefas []Tarefa
	for _, registro := range registros[1:] {
		bruta := map[string]any{}
		for i, campo := range registro {
			if i < len(cabecalho) {
				bruta[cabecalho[i]] = campo
			}
		}
		if strings.TrimSpace(fmt.Sprint(bruta["titulo"])) == "" && bruta["title"] == nil {
			continue
		}
		t, err := montarTarefa(bruta, fonte, fonte)
		if err != nil {
			return nil, err
		}
		tarefas = append(tarefas, t)
	}
	if len(tarefas) == 0 {
		return nil, fmt.Errorf("nenhuma tarefa no CSV da fonte %s", fonte)
	}
	return tarefas, nil
}

// ParseSecoes lê o formato da UI: seções "=== fonte: trello (json)"
// ou "(csv)". Sem seções, tenta JSON e depois CSV como fonte "colado".
func ParseSecoes(texto string) ([]Tarefa, error) {
	type secao struct{ nome, formato, corpo string }
	var secoes []secao
	for _, linha := range strings.Split(texto, "\n") {
		aparada := strings.TrimSpace(linha)
		if resto, ok := strings.CutPrefix(aparada, "=== fonte:"); ok {
			resto = strings.TrimSpace(resto)
			nome, formato := resto, ""
			if i := strings.LastIndex(resto, "("); i >= 0 {
				nome = strings.TrimSpace(resto[:i])
				formato = strings.TrimSuffix(strings.TrimSpace(resto[i+1:]), ")")
			}
			secoes = append(secoes, secao{nome, strings.ToLower(formato), ""})
		} else if len(secoes) > 0 {
			secoes[len(secoes)-1].corpo += linha + "\n"
		}
	}
	if len(secoes) == 0 {
		if tarefas, err := ParseJSON([]byte(texto), "colado"); err == nil {
			return tarefas, nil
		}
		return ParseCSV([]byte(texto), "colado")
	}
	var todas []Tarefa
	for _, s := range secoes {
		var tarefas []Tarefa
		var err error
		if s.formato == "csv" {
			tarefas, err = ParseCSV([]byte(s.corpo), s.nome)
		} else {
			tarefas, err = ParseJSON([]byte(s.corpo), s.nome)
		}
		if err != nil {
			return nil, err
		}
		todas = append(todas, tarefas...)
	}
	return todas, nil
}

func indiceStatus(s string) int {
	for i, v := range statusCanonicos {
		if v == s {
			return i
		}
	}
	return 0
}

func indicePrioridade(p string) int {
	for i, v := range prioridadesCanonicas {
		if v == p {
			return i
		}
	}
	return 1
}

func unicoStr(lista []string, valor string) []string {
	for _, v := range lista {
		if v == valor {
			return lista
		}
	}
	return append(lista, valor)
}

// Espelhar deduplica (mesmo título dobrado), resolve o estado
// canônico (status da cópia mais recente; prioridade maior; prazo
// mais cedo), lista conflitos e monta o plano por fonte já traduzido
// para o vocabulário de cada app.
func Espelhar(tarefas []Tarefa) Resultado {
	fontesSet := map[string]string{} // fonte -> esquema
	for _, t := range tarefas {
		fontesSet[t.Fonte] = t.Esquema
	}
	fontes := make([]string, 0, len(fontesSet))
	for f := range fontesSet {
		fontes = append(fontes, f)
	}
	sort.Strings(fontes)

	grupos := map[string][]Tarefa{}
	var ordem []string
	for _, t := range tarefas {
		chave := dobrar(t.Titulo)
		if _, ok := grupos[chave]; !ok {
			ordem = append(ordem, chave)
		}
		grupos[chave] = append(grupos[chave], t)
	}
	sort.Strings(ordem)

	resultado := Resultado{
		OK: true, Agente: "ara648", DataReferencia: dataReferencia,
		Entradas: len(tarefas), Fontes: fontes,
		PorStatus: map[string]int{}, Tarefas: []Espelhada{},
		Conflitos: []string{}, Plano: []string{},
	}
	for _, chave := range ordem {
		copias := grupos[chave]
		esp := Espelhada{Titulo: copias[0].Titulo, Prioridade: "baixa"}
		// Status: cópia mais recente vence; empate, o mais avançado.
		melhor := copias[0]
		for _, c := range copias[1:] {
			if c.Atualizado > melhor.Atualizado ||
				(c.Atualizado == melhor.Atualizado && indiceStatus(c.Status) > indiceStatus(melhor.Status)) {
				melhor = c
			}
		}
		esp.Status = melhor.Status
		statusVistos, prioridadesVistas, prazosVistos, responsaveis := []string{}, []string{}, []string{}, []string{}
		for _, c := range copias {
			if indicePrioridade(c.Prioridade) > indicePrioridade(esp.Prioridade) {
				esp.Prioridade = c.Prioridade
			}
			if c.Prazo != "" && (esp.Prazo == "" || c.Prazo < esp.Prazo) {
				esp.Prazo = c.Prazo
			}
			if esp.Projeto == "" {
				esp.Projeto = c.Projeto
			}
			if esp.Responsavel == "" {
				esp.Responsavel = c.Responsavel
			}
			esp.Fontes = unicoStr(esp.Fontes, c.Fonte)
			statusVistos = unicoStr(statusVistos, c.Status)
			prioridadesVistas = unicoStr(prioridadesVistas, c.Prioridade)
			if c.Prazo != "" {
				prazosVistos = unicoStr(prazosVistos, c.Prazo)
			}
			if c.Responsavel != "" {
				responsaveis = unicoStr(responsaveis, c.Responsavel)
			}
		}
		sort.Strings(esp.Fontes)
		rotulo := func(lista []string) string { return strings.Join(lista, " × ") }
		// Status só é conflito se algum app realmente distingue os
		// dois estados: o "pendente" do Todoist cobre a_fazer e
		// fazendo, então não contradiz um "Fazendo" do Trello.
		statusConflita := false
		for _, x := range copias {
			for _, y := range copias {
				if x.Status != y.Status &&
					esquemaDe(x.Esquema).Status[x.Status] != esquemaDe(x.Esquema).Status[y.Status] &&
					esquemaDe(y.Esquema).Status[x.Status] != esquemaDe(y.Esquema).Status[y.Status] {
					statusConflita = true
				}
			}
		}
		if statusConflita {
			resultado.Conflitos = append(resultado.Conflitos, fmt.Sprintf(
				"status divergente em '%s': %s (vale o da cópia mais recente: %s)",
				esp.Titulo, rotulo(statusVistos), esp.Status))
		}
		if len(prioridadesVistas) > 1 {
			resultado.Conflitos = append(resultado.Conflitos, fmt.Sprintf(
				"prioridade divergente em '%s': %s (vale a maior: %s)",
				esp.Titulo, rotulo(prioridadesVistas), esp.Prioridade))
		}
		if len(prazosVistos) > 1 {
			resultado.Conflitos = append(resultado.Conflitos, fmt.Sprintf(
				"prazo divergente em '%s': %s (vale o mais cedo: %s)",
				esp.Titulo, rotulo(prazosVistos), esp.Prazo))
		}
		if len(responsaveis) > 1 {
			resultado.Conflitos = append(resultado.Conflitos, fmt.Sprintf(
				"responsável divergente em '%s': %s", esp.Titulo, rotulo(responsaveis)))
		}
		resultado.PorStatus[esp.Status]++
		resultado.Tarefas = append(resultado.Tarefas, esp)

		// Plano de espelho, traduzido para o vocabulário de cada app.
		for _, fonte := range fontes {
			esquema := esquemaDe(fontesSet[fonte])
			rotuloStatus := esquema.Status[esp.Status]
			rotuloPrioridade := esquema.Prioridade[esp.Prioridade]
			var copia *Tarefa
			for i := range copias {
				if copias[i].Fonte == fonte {
					copia = &copias[i]
				}
			}
			switch {
			case copia == nil:
				resultado.Plano = append(resultado.Plano, fmt.Sprintf(
					"criar '%s' em %s (status %q, prioridade %q, prazo %s)",
					esp.Titulo, fonte, rotuloStatus, rotuloPrioridade, formatarPrazo(esp.Prazo, fontesSet[fonte])))
			default:
				var mudancas []string
				// Todoist/GitHub não distinguem fazendo de a_fazer:
				// só cobra status se o rótulo do app muda de verdade.
				if esquema.Status[copia.Status] != rotuloStatus {
					mudancas = append(mudancas, fmt.Sprintf("status %q → %q", esquema.Status[copia.Status], rotuloStatus))
				}
				if copia.Prioridade != esp.Prioridade {
					mudancas = append(mudancas, fmt.Sprintf("prioridade %q → %q", esquema.Prioridade[copia.Prioridade], rotuloPrioridade))
				}
				if copia.Prazo != esp.Prazo && esp.Prazo != "" {
					mudancas = append(mudancas, fmt.Sprintf("prazo %s → %s",
						formatarPrazo(copia.Prazo, fontesSet[fonte]), formatarPrazo(esp.Prazo, fontesSet[fonte])))
				}
				if len(mudancas) == 0 {
					resultado.Plano = append(resultado.Plano, fmt.Sprintf("'%s' já está igual em %s", esp.Titulo, fonte))
				} else {
					resultado.Plano = append(resultado.Plano, fmt.Sprintf(
						"atualizar '%s' em %s (%s)", esp.Titulo, fonte, strings.Join(mudancas, ", ")))
				}
			}
		}
	}
	resultado.Total = len(resultado.Tarefas)
	resultado.Duplicadas = resultado.Entradas - resultado.Total
	sort.Strings(resultado.Conflitos)
	return resultado
}

// ExportarCSV devolve as tarefas espelhadas no vocabulário do esquema
// pedido (pronto para importar naquele app).
func ExportarCSV(r Resultado, esquema string) string {
	e := esquemaDe(esquema)
	var b strings.Builder
	b.WriteString("titulo,status,prioridade,prazo,projeto,responsavel\n")
	escapar := func(s string) string {
		if strings.ContainsAny(s, ",\"\n") {
			return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
		}
		return s
	}
	for _, t := range r.Tarefas {
		linha := []string{t.Titulo, e.Status[t.Status], e.Prioridade[t.Prioridade],
			formatarPrazo(t.Prazo, esquema), t.Projeto, t.Responsavel}
		for i, campo := range linha {
			linha[i] = escapar(campo)
		}
		b.WriteString(strings.Join(linha, ",") + "\n")
	}
	return b.String()
}

func Relatorio(r Resultado) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 648 · Sincronizador de Tarefas (referência %s)\n", r.DataReferencia)
	fmt.Fprintf(&b, "Fontes: %s · entradas: %d · tarefas após espelho: %d · duplicadas fundidas: %d\n\n",
		strings.Join(r.Fontes, ", "), r.Entradas, r.Total, r.Duplicadas)
	for _, status := range statusCanonicos {
		if r.PorStatus[status] == 0 {
			continue
		}
		fmt.Fprintf(&b, "Coluna %s (%d):\n", status, r.PorStatus[status])
		for _, t := range r.Tarefas {
			if t.Status != status {
				continue
			}
			fmt.Fprintf(&b, "  📌 %s — prioridade %s · prazo %s · fontes: %s\n",
				t.Titulo, t.Prioridade, t.Prazo, strings.Join(t.Fontes, ", "))
		}
	}
	fmt.Fprintf(&b, "\nConflitos (%d):\n", len(r.Conflitos))
	for _, c := range r.Conflitos {
		fmt.Fprintf(&b, "  ⚠ %s\n", c)
	}
	fmt.Fprintf(&b, "\nPlano de espelho (%d passos):\n", len(r.Plano))
	for _, p := range r.Plano {
		fmt.Fprintf(&b, "  · %s\n", p)
	}
	return b.String()
}
