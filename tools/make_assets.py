#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Cena: quadro de cortiça com moldura de madeira, três colunas
(A FAZER / FAZENDO / FEITO) e cartões de papel presos por percevejos
coloridos. A animação faz o cartão "Revisar proposta comercial"
viajar do Trello para o Todoist e o GitHub (espelho). Dados reais da
demo (8 entradas, 5 tarefas, 3 duplicadas, 2 conflitos).
"""
import math
import os
import random

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 820, 460


def fonte(tamanho, negrito=False, serifada=False):
    if serifada:
        nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"]
    else:
        nomes = ["DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for nome in nomes:
        caminho = "/usr/share/fonts/truetype/dejavu/" + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


COLUNAS = [
    ("A FAZER", [("Corrigir login mobile", "urgente · 2026-12-17", "github", (181, 83, 60)),
                 ("Pagar fornecedor", "alta · 2026-12-19", "todoist", (217, 123, 54))]),
    ("FAZENDO", [("Revisar proposta", "urgente · 2026-12-18", "trello todoist github", (181, 83, 60))]),
    ("FEITO", [("Atualizar página inicial", "baixa · 2026-12-10", "trello", (122, 154, 91)),
               ("Enviar relatório mensal", "media · 2026-12-20", "trello todoist", (217, 164, 65))]),
]


def cartao(dr, x, y, largura, titulo, detalhe, fontes, cor_pino, angulo=0):
    # cartão desenhado numa camada própria para poder girar
    camada = Image.new("RGBA", (largura + 24, 96), (0, 0, 0, 0))
    d = ImageDraw.Draw(camada)
    d.rounded_rectangle([12, 12, largura + 12, 88], 4, fill=(255, 251, 232),
                        outline=(196, 171, 119), width=2)
    d.text((24, 26), titulo, font=fonte(15, True, True), fill=(58, 42, 26))
    d.text((24, 50), detalhe, font=fonte(12), fill=(106, 81, 54))
    d.text((24, 68), fontes, font=fonte(11), fill=(122, 90, 52))
    cx = largura // 2 + 12
    d.ellipse([cx - 9, 3, cx + 9, 21], fill=cor_pino, outline=(90, 40, 30), width=2)
    d.ellipse([cx - 5, 6, cx - 1, 10], fill=(255, 220, 210))
    return camada.rotate(angulo, expand=True, resample=Image.BICUBIC), (x, y)


def cena(t):
    img = Image.new("RGB", (L, A), (93, 70, 48))
    dr = ImageDraw.Draw(img)
    dr.text((30, 16), "ARA 648 — Sincronizador de Tarefas",
            font=fonte(26, True, True), fill=(240, 223, 188))
    dr.text((30, 50), "8 entradas de trello, todoist e github → 5 tarefas · 3 duplicadas fundidas · 2 conflitos",
            font=fonte(15), fill=(216, 196, 154))
    # moldura + cortiça salpicada (semente fixa = determinístico)
    dr.rounded_rectangle([26, 84, 794, 428], 10, fill=(207, 168, 115),
                         outline=(122, 82, 48), width=14)
    rng = random.Random(648)
    for _ in range(420):
        x, y = rng.randint(44, 776), rng.randint(100, 412)
        r = rng.randint(2, 5)
        cor = rng.choice([(185, 141, 88), (224, 186, 136), (198, 159, 102)])
        dr.ellipse([x - r, y - r, x + r, y + r], fill=cor)
    largura_col = 238
    for i, (rotulo, cartoes) in enumerate(COLUNAS):
        x = 52 + i * (largura_col + 14)
        dr.text((x + largura_col // 2, 104), rotulo, font=fonte(18, True, True),
                fill=(255, 248, 230), anchor="ma")
        for j in range(0, largura_col, 14):  # linha tracejada a giz
            dr.line([(x + j, 134), (x + j + 8, 134)], fill=(255, 248, 230), width=3)
        for j, (titulo, detalhe, fontes, cor) in enumerate(cartoes):
            angulo = -1.6 if (i + j) % 2 == 0 else 1.4
            camada, pos = cartao(dr, x, 150 + j * 112, largura_col - 8,
                                 titulo, detalhe, fontes, cor, angulo)
            img.paste(camada, pos, camada)
    # cartão viajante do espelho: passeia pelas três colunas
    vx = int(70 + 520 * (0.5 - 0.5 * math.cos(t * 2 * math.pi)))
    vy = int(320 + 8 * math.sin(t * 4 * math.pi))
    camada, pos = cartao(dr, vx, vy, 200, "Revisar proposta",
                         "espelho · P1 = urgente", "trello → todoist → github", (46, 125, 107), -2)
    img.paste(camada, pos, camada)
    dr.text((30, 436), "127.0.0.1:6480 · nada sai da máquina",
            font=fonte(13), fill=(216, 196, 154))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(0.12).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0)
    print("print.png e demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
