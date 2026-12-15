# ARA 648 — Sincronizador de Tarefas

![Demonstração do ARA 648](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: quadro de cortiça com cartões presos por percevejos">

**Tarefas espelhadas entre aplicativos de produtividade — o quadro de cortiça com cartões presos por percevejos que traduz Trello, Todoist e GitHub um para o outro, sem sair da sua máquina.**

O ARA 648 lê exportações locais de tarefas (JSON/CSV) de vários
aplicativos, traduz status, prioridade e prazo de cada esquema para
um vocabulário canônico, deduplica a mesma tarefa espelhada em vários
apps, aponta os conflitos e monta o **plano de espelho**: o que criar
e o que atualizar em cada app, já traduzido de volta para o
vocabulário dele. É uma ferramenta local e determinística em Go, só
com a biblioteca padrão — nenhum app é acessado, nenhuma credencial é
pedida.

## O que ele faz

- **Esquemas conhecidos** — `trello` (A fazer/Fazendo/Feito),
  `todoist` (pendente/concluída, **P1 é a prioridade máxima** — o
  espelho inverte), `github` (open/in progress/closed,
  `priority: high`, prazo mm/dd/aaaa), `planilha` (pendente/em
  andamento/concluído) e `generico`. Sinônimos em português e inglês
  são aceitos na leitura.
- **Vocabulário canônico** — status `a_fazer → fazendo → feito`
  (+ `cancelado`), prioridade `baixa < media < alta < urgente` e
  prazo em `AAAA-MM-DD`.
- **Deduplicação** — mesmo título (sem acento/caixa) em vários apps
  vira um cartão só, com todas as fontes registradas.
- **Conflitos honestos** — status, prioridade, prazo e responsável
  divergentes são listados com a regra de resolução (status da cópia
  mais recente, prioridade maior, prazo mais cedo). Esquemas que não
  distinguem dois estados não geram falso conflito: o "pendente" do
  Todoist não contradiz o "Fazendo" do Trello.
- **Plano de espelho traduzido** — para cada tarefa × app: `criar`,
  `atualizar (status "A fazer" → "Feito")` ou `já está igual`, sempre
  no vocabulário e no formato de prazo daquele app.
- **Exportação CSV por esquema** — as tarefas espelhadas prontas para
  importar no app escolhido.

## Demonstração (valores conferidos)

```console
$ ./bin/ara648 demo
ARA 648 · Sincronizador de Tarefas (referência 2026-12-15)
Fontes: github, todoist, trello · entradas: 8 · tarefas após espelho: 5 · duplicadas fundidas: 3

Coluna a_fazer (2):
  📌 Corrigir login mobile — prioridade urgente · prazo 2026-12-17 · fontes: github
  📌 Pagar fornecedor — prioridade alta · prazo 2026-12-19 · fontes: todoist
Coluna fazendo (1):
  📌 Revisar proposta comercial — prioridade urgente · prazo 2026-12-18 · fontes: github, todoist, trello
Coluna feito (2):
  📌 Atualizar página inicial — prioridade baixa · prazo 2026-12-10 · fontes: trello
  📌 Enviar relatório mensal — prioridade media · prazo 2026-12-20 · fontes: todoist, trello

Conflitos (2):
  ⚠ prioridade divergente em 'Revisar proposta comercial': alta × urgente (vale a maior: urgente)
  ⚠ status divergente em 'Enviar relatório mensal': a_fazer × feito (vale o da cópia mais recente: feito)
```

A demo embutida (offline, dados fictícios, referência 2026-12-15) lê
**8 entradas** de **3 apps** e espelha para **5 tarefas** (2 a fazer,
1 fazendo, 2 feitas), com **3 duplicadas fundidas**, **2 conflitos**
e um plano de **15 passos** (7 criações, 3 atualizações e 5 "já está
igual").

![Interface: quadro de cortiça com cartões por coluna](assets/print.png)

![Gráfico da demo](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```console
$ ./bin/ara648 demo
$ ./bin/ara648 espelhar exemplo/trello.json exemplo/todoist.csv exemplo/github.json
$ ./bin/ara648 espelhar --json exemplo/trello.json exemplo/todoist.csv
$ ./bin/ara648 exportar todoist exemplo/trello.json exemplo/todoist.csv exemplo/github.json
$ ./bin/ara648 serve            # http://127.0.0.1:6480
$ ./bin/ara648 --version
```

Nos comandos com arquivos, a fonte/esquema é o nome do arquivo sem
extensão (`trello`, `todoist`, `github` nos exemplos) — ou o campo
`"esquema"` dentro do JSON, quando presente. Formatos aceitos: JSON
`{"fonte":…,"esquema":…,"tarefas":[…]}` (ou lista pura) e CSV com
cabeçalho `titulo,status,prioridade,prazo,projeto,responsavel,atualizado`.

## Interface web

`serve` abre o **quadro de cortiça** em `http://127.0.0.1:6480`:
moldura de madeira, colunas riscadas a giz (A fazer / Fazendo /
Feito) e cartões de papel levemente tortos presos por percevejos
coloridos, com selo de prioridade e fontes. Dá para colar outras
exportações em seções `=== fonte: trello (json)` ou
`=== fonte: todoist (csv)` e prender no quadro na hora.

## API JSON (só 127.0.0.1:6480)

| Rota | Método | O que faz |
| --- | --- | --- |
| `/api/health` | GET | `{"ok":true,"agente":"ara648","porta":6480}` |
| `/api/demo` | GET | resultado completo da demo (tarefas, conflitos, plano) |
| `/api/espelhar` | POST | corpo em seções `=== fonte: nome (json\|csv)`; devolve o mesmo JSON |

## Testes

```console
$ make check   # go vet + go test + gráfico byte a byte + demo/espelhar/exportar nos exemplos
```

São 11 testes cobrindo os valores conferidos da demo, o mapeamento
dos esquemas (P1 do Todoist, `priority:` do GitHub), prazos por
esquema (mm/dd × dd/mm × ISO), resolução de conflitos, o plano
traduzido para cada app, a exportação CSV, erros descritivos, o
gráfico determinístico e o servidor (health/demo/POST/página/400/405).
Demo, testes e CI são 100% offline.

## Privacidade

Tudo roda em `127.0.0.1`, sem rede externa, sem telemetria e sem
contas. Suas tarefas nunca saem da máquina; o ARA 648 só lê os
arquivos que você indicar e devolve quadro, conflitos e plano.
Aplicar o plano em cada aplicativo é passo seu, com as suas
credenciais fora daqui.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).

Família ARA 6xx · Automação & Integrações.
