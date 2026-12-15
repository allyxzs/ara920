#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 920.

Cena: pregão antigo — quadro de cotações verde com moldura de latão,
fita ticker de papel correndo (animada no GIF) e a máquina ticker.
Os números vêm da série FICTÍCIA de exemplo/serie-ficticia.csv,
calculados aqui do mesmo jeito que o núcleo Go calcula.
"""
import csv
import math
import statistics
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
LARGURA, ALTURA = 820, 460

MADEIRA = (51, 34, 15)
MADEIRA_CLARA = (58, 40, 23)
LOUSA = (33, 61, 46)
LOUSA_CLARA = (47, 82, 64)
LATAO = (201, 162, 77)
LATAO_ESCURO = (110, 82, 32)
PAPEL = (246, 238, 211)
TINTA = (61, 44, 16)
CREME = (242, 231, 201)
DOURADO = (227, 184, 60)
TERRACOTA = (217, 138, 118)


def fonte(nome, tamanho):
    caminhos = [
        f"/usr/share/fonts/truetype/dejavu/{nome}",
        f"/usr/share/fonts/{nome}",
    ]
    for caminho in caminhos:
        if Path(caminho).exists():
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)
SERIF = lambda t: fonte("DejaVuSerif.ttf", t)
SERIF_I = lambda t: fonte("DejaVuSerif-Italic.ttf", t)
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)


def carregar_demo():
    with open(RAIZ / "exemplo" / "serie-ficticia.csv", newline="") as f:
        linhas = list(csv.DictReader(f))
    datas = [l["data"] for l in linhas]
    precos = [float(l["fechamento"]) for l in linhas]
    logs = [math.log(precos[i] / precos[i - 1]) for i in range(1, len(precos))]
    simples = [precos[i] / precos[i - 1] - 1 for i in range(1, len(precos))]
    pico, mdd, pico_data, vale_data = precos[0], 0.0, datas[0], datas[0]
    pico_atual, pico_atual_data = precos[0], datas[0]
    for data, preco in zip(datas, precos):
        if preco > pico_atual:
            pico_atual, pico_atual_data = preco, data
        if preco / pico_atual - 1 < mdd:
            mdd, pico_data, vale_data = preco / pico_atual - 1, pico_atual_data, data
    return {
        "datas": datas,
        "precos": precos,
        "retorno": precos[-1] / precos[0] - 1,
        "vol": statistics.stdev(logs) * math.sqrt(252),
        "ma5": sum(precos[-5:]) / 5,
        "ma20": sum(precos[-20:]) / 20,
        "mdd": mdd,
        "pico_data": pico_data,
        "vale_data": vale_data,
        "melhor": max(simples),
        "pior": min(simples),
    }


def num(v):
    return f"{v:.2f}".replace(".", ",")


def pct(v):
    return ("+" if v >= 0 else "-") + f"{abs(v) * 100:.2f}%".replace(".", ",")


def desenhar(demo, deslocamento_fita):
    img = Image.new("RGB", (LARGURA, ALTURA), MADEIRA)
    d = ImageDraw.Draw(img)
    # tábuas da parede
    for x in range(0, LARGURA, 92):
        d.rectangle([x, 0, x + 45, ALTURA], fill=MADEIRA_CLARA)

    # placa de latão do letreiro
    d.rounded_rectangle([238, 14, 582, 66], radius=6, fill=LATAO, outline=(92, 69, 21), width=3)
    d.text((410, 30), "PREGÃO · ARA 920", font=SERIF_B(24), fill=(43, 29, 8), anchor="mm")
    d.text((410, 54), "Economia & Mercados", font=SERIF_I(13), fill=(43, 29, 8), anchor="mm")

    # fita ticker de papel
    d.rectangle([-10, 78, LARGURA + 10, 108], fill=PAPEL)
    for x in range(0, LARGURA, 16):
        d.ellipse([x + 3, 74, x + 11, 82], fill=MADEIRA)
        d.ellipse([x + 3, 104, x + 11, 112], fill=MADEIRA)
    precos, datas = demo["precos"], demo["datas"]
    trechos = []
    for i in range(len(precos) - 14, len(precos)):
        r = precos[i] / precos[i - 1] - 1
        trechos.append(f"FICT {datas[i][5:]} {num(precos[i])} {'▲' if r >= 0 else '▼'} {pct(r)}")
    texto_fita = "   ·   ".join(trechos) + "   ·   "
    largura_texto = d.textlength(texto_fita, font=MONO_B(15))
    x = -(deslocamento_fita % largura_texto)
    while x < LARGURA:
        d.text((x, 93), texto_fita, font=MONO_B(15), fill=TINTA, anchor="lm")
        x += largura_texto

    # quadro de cotações
    d.rectangle([36, 126, 784, 404], fill=LOUSA, outline=LATAO, width=4)
    d.rectangle([46, 136, 774, 394], outline=LATAO_ESCURO, width=2)
    d.rectangle([46, 136, 774, 394], fill=LOUSA_CLARA)
    d.rectangle([46, 136, 774, 394], outline=LATAO_ESCURO, width=2)
    d.text((410, 154), "QUADRO DE COTAÇÕES — SÉRIE FICTÍCIA DA DEMO",
           font=SERIF_B(17), fill=(232, 217, 168), anchor="mm")
    d.text((410, 176), "60 fechamentos inventados · não é cotação real · sem dados ao vivo",
           font=SERIF_I(13), fill=(207, 224, 207), anchor="mm")

    linhas = [
        ("Fechamento", f"{num(precos[0])} → {num(precos[-1])}"),
        ("Retorno total", pct(demo["retorno"])),
        ("Volatilidade (×√252)", num(demo["vol"] * 100) + "% ao ano"),
        ("Média curta (5)", num(demo["ma5"])),
        ("Média longa (20)", num(demo["ma20"])),
        ("Drawdown máximo", pct(demo["mdd"])),
        ("Melhor / pior dia", f"{pct(demo['melhor'])} / {pct(demo['pior'])}"),
    ]
    y = 206
    for rotulo, valor in linhas:
        d.text((76, y), rotulo, font=SERIF(16), fill=CREME, anchor="lm")
        d.text((396, y), valor, font=MONO_B(16), fill=(255, 217, 122), anchor="rm")
        for px in range(76, 396, 8):
            d.point((px, y + 13), fill=(150, 160, 140))
        y += 27

    # linha da série + médias no quadro
    gx0, gx1, gy0, gy1 = 428, 748, 204, 348
    minimo, maximo = min(precos), max(precos)

    def ponto(i, v):
        return (gx0 + (gx1 - gx0) * i / (len(precos) - 1),
                gy1 - (gy1 - gy0) * (v - minimo) / (maximo - minimo))

    def media(janela):
        return [ponto(i, sum(precos[i - janela + 1:i + 1]) / janela)
                for i in range(janela - 1, len(precos))]

    d.line(media(20), fill=TERRACOTA, width=2)
    d.line(media(5), fill=DOURADO, width=2)
    d.line([ponto(i, v) for i, v in enumerate(precos)], fill=CREME, width=3)
    d.text((748, 382), "fechamento · média 5 · média 20",
           font=SERIF_I(12), fill=(207, 224, 207), anchor="rm")
    d.text((76, 382), f"pico {demo['pico_data']} → vale {demo['vale_data']}",
           font=SERIF_I(12.5), fill=(207, 224, 207), anchor="lm")

    # aviso na base
    d.rectangle([150, 416, 670, 446], fill=(0, 0, 0))
    d.rectangle([150, 416, 670, 446], outline=LATAO, width=2)
    d.text((410, 431), "dados fictícios — NÃO é recomendação de investimento",
           font=SERIF_B(14), fill=(232, 217, 168), anchor="mm")
    return img


def main():
    demo = carregar_demo()
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    desenhar(demo, 0).save(assets / "print.png")
    quadros = [desenhar(demo, i * 46) for i in range(12)]
    quadros[0].save(
        assets / "demo.gif",
        save_all=True,
        append_images=quadros[1:],
        duration=220,
        loop=0,
    )
    print(f"print.png e demo.gif (12 quadros) gerados em {assets}")


if __name__ == "__main__":
    main()
