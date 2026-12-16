#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 140 com PIL,
refletindo o preto espacial de vidro com neon roxo/azul e órbitas."""
import math
import os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(RAIZ, "assets")
os.makedirs(ASSETS, exist_ok=True)

def fonte(tamanho, negrito=False):
    nome = "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"
    caminho = f"/usr/share/fonts/truetype/dejavu/{nome}"
    return ImageFont.truetype(caminho, tamanho) if os.path.exists(caminho) else ImageFont.load_default()

FUNDO = (5, 5, 16)
ROXO = (167, 139, 250)
AZUL = (96, 165, 250)
TEXTO = (245, 243, 255)
MUTED = (165, 180, 252)
VIDRO = (24, 18, 54)
BORDA = (92, 74, 160)

PLANETAS = [
    ("Mercúrio", (184, 168, 154), 0.387, 2439.7),
    ("Vênus", (232, 192, 125), 0.723, 6051.8),
    ("Terra", (79, 156, 249), 1.000, 6371.0),
    ("Marte", (224, 122, 79), 1.524, 3389.5),
    ("Júpiter", (217, 180, 140), 5.203, 69911.0),
    ("Saturno", (227, 207, 158), 9.537, 58232.0),
    ("Urano", (143, 216, 221), 19.19, 25362.0),
    ("Netuno", (95, 125, 249), 30.07, 24622.0),
]

def fundo_gradiente(w, h):
    img = Image.new("RGB", (w, h), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    for i in range(h):
        t = i / h
        d.line([(0, i), (w, i)], fill=(int(5 + 10 * t), int(5 + 6 * t), int(16 + 26 * t)))
    d.ellipse([w - 440, -280, w + 180, 320], fill=(124, 58, 237, 56))
    d.ellipse([-280, h - 260, 340, h + 240], fill=(37, 99, 235, 44))
    for i in range(130):
        x = (i * 197 + 53) % w
        y = (i * 113 + 29) % h
        r = 1 + (i % 2)
        d.ellipse([x - r, y - r, x + r, y + r], fill=(196, 181, 253, 150))
    return img

def orbitas(d, centro, raio_max, giro=0.0, destaque="Marte"):
    cx, cy = centro
    angulos = [-38, 24, -72, 48, -18, 66, -54, 12]
    for i, (nome, cor, ua, raio_km) in enumerate(PLANETAS):
        r = 40 + (raio_max - 40) * math.log10(1 + ua) / math.log10(31.07)
        d.ellipse([cx - r, cy - r * 0.92, cx + r, cy + r * 0.92],
                  outline=(165, 180, 252, 90), width=2)
        rad = math.radians(angulos[i] + giro * (30 / (i + 2)))
        px, py = cx + r * math.cos(rad), cy + r * 0.92 * math.sin(rad)
        tam = 5 + 12 * math.log10(1 + raio_km / 6371)
        if nome == "Saturno":
            d.ellipse([px - tam * 2.1, py - tam * 0.62, px + tam * 2.1, py + tam * 0.62],
                      outline=cor + (210,), width=4)
        if nome == destaque:
            d.ellipse([px - tam - 9, py - tam - 9, px + tam + 9, py + tam + 9],
                      outline=(196, 181, 253, 200), width=3)
        d.ellipse([px - tam, py - tam, px + tam, py + tam], fill=cor,
                  outline=(224, 231, 255), width=2)
        d.text((px, py - tam - 16), nome, font=fonte(16, True), fill=TEXTO, anchor="mm")
    d.ellipse([cx - 24, cy - 24, cx + 24, cy + 24], fill=(251, 191, 36, 70))
    d.ellipse([cx - 17, cy - 17, cx + 17, cy + 17], fill=(251, 191, 36),
              outline=(253, 230, 138), width=4)

def cartao(d, caixa, raio=22):
    d.rounded_rectangle(caixa, radius=raio, fill=VIDRO + (215,), outline=BORDA, width=2)

def desenhar_print():
    W, H = 1280, 800
    img = fundo_gradiente(W, H)
    d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([48, 40, 116, 108], fill=(109, 40, 217))
    d.ellipse([62, 52, 92, 82], fill=(196, 181, 253, 160))
    d.text((82, 76), "140", font=fonte(22, True), fill=TEXTO, anchor="mm")
    d.text((136, 48), "Astronomia Básica", font=fonte(36, True), fill=TEXTO)
    d.text((138, 92), "céu, planetas e escalas do universo · local e privado",
           font=fonte(19), fill=MUTED)
    for i, rotulo in enumerate(["Terra", "Marte", "Júpiter", "Netuno"]):
        x = 796 + i * 112
        ativo = rotulo == "Marte"
        d.rounded_rectangle([x, 52, x + 102, 96], radius=22,
                            fill=ROXO if ativo else VIDRO, outline=BORDA, width=2)
        d.text((x + 51, 74), rotulo, font=fonte(16, ativo),
               fill=(11, 6, 32) if ativo else TEXTO, anchor="mm")
    cartao(d, [48, 136, 1232, 548], 28)
    d.text((80, 158), "O Sistema Solar, do alto", font=fonte(26, True), fill=TEXTO)
    d.text((80, 194), "Órbitas em escala logarítmica — clique num planeta para comparar.",
           font=fonte(18), fill=MUTED)
    orbitas(d, (640, 376), 182)
    cartao(d, [48, 572, 640, 752])
    d.text((80, 592), "MARTE EM FOCO", font=fonte(17, True), fill=(221, 214, 254))
    numeros = [("1,52 UA", "distância do Sol"), ("687 dias", "duração do ano"),
               ("2 luas", "Fobos e Deimos"), ("12,7 min", "luz do Sol até lá")]
    for i, (v, r) in enumerate(numeros):
        x = 80 + (i % 2) * 268
        y = 626 + (i // 2) * 62
        d.text((x, y), v, font=fonte(28, True), fill=TEXTO)
        d.text((x, y + 36), r, font=fonte(15), fill=MUTED)
    cartao(d, [664, 572, 1232, 752])
    d.text((696, 592), "VOCÊ, NESSE PLANETA", font=fonte(17, True), fill=(221, 214, 254))
    d.text((696, 630), "70 kg viram 26,5 kg de peso", font=fonte(26, True), fill=TEXTO)
    d.text((696, 674), "30 anos viram 15,95 anos marcianos", font=fonte(23, True), fill=ROXO)
    d.text((696, 718), "arraste massa e idade e compare", font=fonte(17), fill=MUTED)
    img.save(os.path.join(ASSETS, "print.png"))

def desenhar_gif():
    W, H = 960, 540
    quadros = []
    for f in range(30):
        img = fundo_gradiente(W, H)
        d = ImageDraw.Draw(img, "RGBA")
        d.text((44, 34), "ARA 140 · Astronomia Básica", font=fonte(30, True), fill=TEXTO)
        d.text((44, 76), "os planetas girando em volta do Sol (escala logarítmica)",
               font=fonte(20), fill=MUTED)
        cartao(d, [36, 116, 924, 500], 24)
        orbitas(d, (480, 310), 262, giro=f * 4.0)
        quadros.append(img)
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)

if __name__ == "__main__":
    desenhar_print()
    desenhar_gif()
    print("assets gerados: print.png, demo.gif")
