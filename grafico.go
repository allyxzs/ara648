package main

// Gráfico SVG determinístico gerado pelo próprio agente (demo):
// cartões por coluna do quadro de cortiça.

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	r := demoResultado()
	barras := []struct {
		nome  string
		valor int
		cor   string
	}{
		{"a fazer", r.PorStatus["a_fazer"], "#d9a441"},
		{"fazendo", r.PorStatus["fazendo"], "#b5533c"},
		{"feito", r.PorStatus["feito"], "#2e7d6b"},
		{"duplicadas fundidas", r.Duplicadas, "#7a5a34"},
		{"conflitos", len(r.Conflitos), "#8f3a26"},
	}
	maior := 1
	for _, b := range barras {
		if b.valor > maior {
			maior = b.valor
		}
	}
	var corpo strings.Builder
	y := 108
	for _, b := range barras {
		largura := 400 * b.valor / maior
		fmt.Fprintf(&corpo,
			"<text x=\"40\" y=\"%d\" font-size=\"15\" fill=\"#3a2a1a\">%s</text>"+
				"<rect x=\"240\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"3\" fill=\"%s\"/>"+
				"<circle cx=\"%d\" cy=\"%d\" r=\"6\" fill=\"#c0392b\" stroke=\"#7b241c\" stroke-width=\"2\"/>"+
				"<text x=\"%d\" y=\"%d\" font-size=\"15\" fill=\"#3a2a1a\">%d</text>\n",
			y+16, b.nome, y, largura, b.cor, 240+10, y+11, 252+largura, y+16, b.valor)
		y += 38
	}
	return fmt.Sprintf(
		"<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"400\" "+
			"viewBox=\"0 0 760 400\" font-family=\"Georgia, serif\">\n"+
			"<rect width=\"760\" height=\"400\" fill=\"#c89b6a\"/>\n"+
			"<rect x=\"14\" y=\"14\" width=\"732\" height=\"372\" fill=\"#d9b07c\" stroke=\"#8a5f36\" stroke-width=\"6\"/>\n"+
			"<text x=\"40\" y=\"52\" font-size=\"24\" fill=\"#3a2a1a\">ARA 648 — Sincronizador de Tarefas</text>\n"+
			"<text x=\"40\" y=\"80\" font-size=\"15\" fill=\"#6a5136\">demo local: %d entradas de %d apps · "+
			"%d tarefas espelhadas · %d passos no plano</text>\n%s</svg>\n",
		r.Entradas, len(r.Fontes), r.Total, len(r.Plano), corpo.String())
}
