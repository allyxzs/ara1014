#!/usr/bin/env python3
"""Generate logo.svg, print.png and demo.gif (PIL). grafico.svg comes from the agent itself."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
A="#2dd4bf"; B="#38bdf8"; BG="#041210"
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def font(s):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf","/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p,s)
    return ImageFont.load_default()
os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
logo=f"""<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 128 128"><rect width="128" height="128" rx="28" fill="#041210"/><circle cx="64" cy="58" r="34" fill="none" stroke="#2dd4bf" stroke-width="7"/><path d="M20 92 Q64 66 108 92" stroke="#38bdf8" stroke-width="7" fill="none" stroke-linecap="round"/><text x="64" y="66" text-anchor="middle" font-family="sans-serif" font-size="22" font-weight="bold" fill="#fff">1014</text></svg>\n"""
open(os.path.join(ROOT,"assets/logo.svg"),"w").write(logo)
def frame(step=0):
    im=Image.new("RGB",(1200,675),hx(BG)); d=ImageDraw.Draw(im,"RGBA")
    for i in range(7): d.ellipse([760+i*46,-160+i*8,1240+i*46,320+i*8],fill=hx(B)+(28,))
    d.rounded_rectangle([56,48,250,96],24,fill=hx(A)); d.text((78,60),"ARA 1014",font=font(28),fill=(8,16,24))
    d.text((56,120),"Ocean Laboratory",font=font(58),fill=(238,242,255))
    d.text((56,196),"Simulate CO₂, warming, pH and sea level in a local tank.",font=font(27),fill=(199,210,254))
    vals=[0.92,0.64,0.78,0.45,0.58]
    for i,v in enumerate(vals):
        x=56+i*216; h=int(150*v*(0.82+0.18*((step+i)%5)/4))
        d.rounded_rectangle([x,300,x+188,590],24,fill=(255,255,255,22),outline=hx(A)+(160,),width=2)
        d.rounded_rectangle([x+22,560-h,x+166,560],14,fill=hx(A if i%2==0 else B))
        d.text((x+22,322),str(round(v*100)),font=font(44),fill=hx(A))
    d.text((56,622),"EN · PT · ES   127.0.0.1:10140",font=font(24),fill=(174,185,212))
    return im
frame(4).save(os.path.join(ROOT,"assets/print.png"))
frames=[frame(i) for i in range(12)]
frames[0].save(os.path.join(ROOT,"assets/demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
print("assets ok")
