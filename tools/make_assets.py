#!/usr/bin/env python3
"""Desenha assets/print.png e assets/demo.gif refletindo a UI escura real (PIL)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
BG = (16, 12, 26); ACENTO = (168, 85, 247); CLARO = (233, 213, 255); TEXTO = (240, 238, 255); MUTED = (168, 160, 200)
TITULO = 'Impressão 3D Básica'; SUB = 'modelagem, fatiamento e primeiros objetos'; NUMEROS = [('350', 'camadas do suporte'), ('~2h', 'tempo estimado'), ('R$ 4', 'custo em PLA')]; CARTOES = [('PLA', 'bico 200 °C'), ('20%', 'preenchimento'), ('0,20 mm', 'camada')]

def fonte(tam, negrito=False):
    nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()

def cartao(d, xy, r=22, fill=(255,255,255,14), outline=None):
    d.rounded_rectangle(xy, radius=r, fill=fill, outline=outline or ACENTO+(90,), width=2)

def heroi(d, caixa, t):
    x0,y0,x1,y1 = caixa
    # impressora: pórtico, bocal e camadas empilhadas crescendo com t
    d.rounded_rectangle([x0+50,y0+36,x1-50,y0+52],radius=8,fill=ACENTO+(255,))
    d.rounded_rectangle([x0+50,y0+36,x0+66,y1-70],radius=8,fill=ACENTO+(110,))
    d.rounded_rectangle([x1-66,y0+36,x1-50,y1-70],radius=8,fill=ACENTO+(110,))
    bx=x0+(x1-x0)*(0.32+0.36*t)
    d.polygon([(bx-20,y0+52),(bx+20,y0+52),(bx,y0+92)],fill=CLARO+(255,))
    total=18; vis=max(2,int(total*t))
    for i in range(vis):
        wdt=(x1-x0)*0.44*(1-i*0.012); cx=(x0+x1)/2
        y=y1-84-i*13
        d.rounded_rectangle([cx-wdt/2,y-9,cx+wdt/2,y],radius=4,fill=ACENTO+(140+int(115*i/total),))
    d.rounded_rectangle([x0+34,y1-70,x1-34,y1-54],radius=8,fill=(255,255,255,28))
    d.text(((x0+x1)/2-90,y1-40),f"{int(350*t)} camadas · PLA",font=fonte(18,True),fill=CLARO)

def base(W,H,t):
    img = Image.new("RGB",(W,H),BG); d = ImageDraw.Draw(img,"RGBA")
    for i in range(28):
        d.ellipse([W*0.62+i*9,-H*0.45+i*7,W*1.25+i*9,H*0.35+i*7],fill=ACENTO+(4,))
    # pílulas de navegação
    x=48
    for i,rot in enumerate(["ARA 196","Fundamentos & Aprendizado","127.0.0.1:1960"]):
        w=30+len(rot)*11
        d.rounded_rectangle([x,36,x+w,72],radius=18,fill=ACENTO+(255,) if i==0 else (255,255,255,16))
        d.text((x+14,45),rot,font=fonte(17,True),fill=(255,255,255) if i==0 else TEXTO)
        x+=w+12
    d.text((48,96),TITULO,font=fonte(46,True),fill=TEXTO)
    d.text((48,152),SUB,font=fonte(20),fill=MUTED)
    caixa=(48,205,int(W*0.58),H-120)
    cartao(d,caixa); heroi(d,caixa,t)
    # números grandes
    nx=int(W*0.58)+28; nw=W-nx-48
    for i,(num,rot) in enumerate(NUMEROS):
        y=205+i*((H-325)//3)
        cartao(d,(nx,y,W-48,y+(H-325)//3-14))
        d.text((nx+24,y+16),num,font=fonte(42,True),fill=CLARO)
        d.text((nx+24,y+70),rot.upper(),font=fonte(15),fill=MUTED)
    # cartões inferiores
    cw=(W-96-28)//3
    for i,(tit,txt) in enumerate(CARTOES):
        x=48+i*(cw+14); y=H-96
        cartao(d,(x,y,x+cw,H-36),r=16)
        d.text((x+16,y+10),tit,font=fonte(17,True),fill=TEXTO)
        d.text((x+16,y+34),txt,font=fonte(14),fill=MUTED)
    return img

def main():
    os.makedirs(os.path.join(RAIZ,"assets"),exist_ok=True)
    base(1200,760,1.0).save(os.path.join(RAIZ,"assets","print.png"))
    quadros=[base(880,560,i/23) for i in range(24)]
    quadros[0].save(os.path.join(RAIZ,"assets","demo.gif"),save_all=True,append_images=quadros[1:],duration=110,loop=0)
    print("print.png e demo.gif gerados")

if __name__=="__main__":
    main()
