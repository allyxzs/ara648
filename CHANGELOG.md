# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 648 Sincronizador de Tarefas: lê exportações
  JSON/CSV de aplicativos locais (esquemas trello, todoist, github,
  planilha e genérico), traduz status/prioridade/prazo para um
  vocabulário canônico (inclusive o P1 do Todoist como prioridade
  máxima e o prazo mm/dd do GitHub), deduplica tarefas espelhadas,
  aponta conflitos e monta o plano de espelho já traduzido de volta
  para cada app, com exportação CSV por esquema e interface web em
  127.0.0.1:6480 (quadro de cortiça com cartões e percevejos).
- Demo e testes 100% offline; nenhum aplicativo é acessado e nenhuma
  credencial é pedida.
