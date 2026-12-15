package main

// Demo determinística offline: 3 apps fictícios (trello JSON,
// todoist CSV, github JSON), 8 entradas, referência 2026-12-15.

const demoSecoes = `=== fonte: trello (json)
{"fonte":"trello","esquema":"trello","tarefas":[
 {"titulo":"Revisar proposta comercial","status":"Fazendo","prioridade":"alta","prazo":"2026-12-18","projeto":"Vendas","responsavel":"Ana","atualizado":"2026-12-14"},
 {"titulo":"Enviar relatório mensal","status":"A fazer","prioridade":"média","prazo":"2026-12-20","projeto":"Operações","responsavel":"Bruno","atualizado":"2026-12-13"},
 {"titulo":"Atualizar página inicial","status":"Feito","prioridade":"baixa","prazo":"2026-12-10","projeto":"Marketing","responsavel":"Carla","atualizado":"2026-12-10"}
]}
=== fonte: todoist (csv)
titulo,status,prioridade,prazo,projeto,responsavel,atualizado
Revisar proposta comercial,pendente,P1,18/12/2026,Vendas,Ana,2026-12-14
Enviar relatório mensal,concluída,P3,20/12/2026,Operações,Bruno,2026-12-14
Pagar fornecedor,pendente,P2,19/12/2026,Financeiro,Diego,2026-12-12
=== fonte: github (json)
{"fonte":"github","esquema":"github","tarefas":[
 {"title":"Revisar proposta comercial","status":"in progress","priority":"priority: high","due":"12/18/2026","project":"Vendas","assignee":"Ana","updated":"2026-12-14"},
 {"title":"Corrigir login mobile","status":"open","priority":"priority: urgent","due":"12/17/2026","project":"Produto","assignee":"Elisa","updated":"2026-12-15"}
]}
`

func demoResultado() Resultado {
	tarefas, err := ParseSecoes(demoSecoes)
	if err != nil {
		panic(err)
	}
	return Espelhar(tarefas)
}
