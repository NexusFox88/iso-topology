#!/usr/bin/env python3
"""Render the editable beginner article figures; requires Go-built isotopo and resvg."""
from pathlib import Path
import argparse, os, subprocess, xml.etree.ElementTree as E
parser=argparse.ArgumentParser()
parser.add_argument('--output-dir',type=Path,required=True)
args=parser.parse_args()
SOURCE=Path(__file__).resolve().parent
P=args.output_dir.resolve();P.mkdir(parents=True,exist_ok=True)
BIN=os.environ.get('ISOTOPO_BIN','isotopo')
BG='#F6F8FC';INK='#182B46';MUTED='#64748B';NS='http://www.w3.org/2000/svg';E.register_namespace('',NS)
for name in ['hero','expanded']:
 subprocess.run([str(BIN),'render',str(SOURCE/'scenes'/(name+'.json')),str(P/name)],check=True)
def el(tag,a,r=None,s=None):
 e=E.Element('{'+NS+'}'+tag,{k:str(v) for k,v in a.items()});e.text=s
 if r is not None:r.append(e)
 return e
def txt(r,x,y,s,size=24,color=INK,weight='400',family='Arial, sans-serif'):
 el('text',{'x':x,'y':y,'font-size':size,'font-family':family,'font-weight':weight,'fill':color},r,s)
def base(h,kicker,title,sub):
 r=el('svg',{'width':1600,'height':h,'viewBox':f'0 0 1600 {h}'});el('rect',{'width':1600,'height':h,'fill':BG},r)
 el('rect',{'x':64,'y':50,'width':9,'height':18,'rx':2,'fill':'#4A76BF'},r);txt(r,88,66,kicker,18,MUTED,'600');txt(r,64,145,title,54,weight='700');txt(r,66,191,sub,25,MUTED);return r
def embed(r,name,x,y,w,h):
 s=E.parse(P/name/'topology.svg').getroot();s.attrib.update({'x':str(x),'y':str(y),'width':str(w),'height':str(h),'preserveAspectRatio':'xMidYMid meet'});r.append(s)
def save(r,name):
 E.ElementTree(r).write(P/(name+'.svg'),encoding='unicode')
 subprocess.run(['resvg',str(P/(name+'.svg')),str(P/(name+'.png'))],check=True)
 for width in [320,576,1600]:
  subprocess.run(['resvg','--width',str(width),str(P/(name+'.svg')),str(P/(name+f'-{width}.png'))],check=True)
r=base(900,'ISO-TOPOLOGY / OPEN-SOURCE ARCHITECTURE DIAGRAMS','Explain your app with a picture.','Describe the system in text. Render an SVG. Keep the source for the next change.')
embed(r,'hero',50,235,1500,500)
for x,n,title,sub in [(64,'01','Start with the user','Who is this system for?'),(580,'02','Follow the request','Which service handles the work?'),(1090,'03','Show the dependencies','Which model and data does it need?')]:
 el('line',{'x1':x,'y1':765,'x2':x+430,'y2':765,'stroke':'#D5DFEB'},r);txt(r,x,805,n+'  '+title,24,weight='600');txt(r,x,845,sub,21,MUTED)
save(r,'01-overview')
r=base(672,'ISO-TOPOLOGY','Your app, explained.','Editable architecture diagrams from text.')
embed(r,'hero',420,205,1140,440);txt(r,64,360,'Text → SVG',35,weight='600');txt(r,64,410,'README · Design review',23,MUTED);txt(r,64,450,'Team onboarding',23,MUTED);save(r,'00-cover')
r=base(900,'THE NEXT CHANGE','Give long-running work its own path.','The API queues a job. A worker processes it and writes to the database.')
embed(r,'expanded',35,235,1530,480)
for x,title,sub in [(64,'Add the job queue','Make the handoff visible.'),(580,'Add the worker','Show where background work runs.'),(1090,'Move the database write','The worker now owns this step.')]:
 el('line',{'x1':x,'y1':760,'x2':x+430,'y2':760,'stroke':'#D5DFEB'},r);txt(r,x,810,title,25,weight='600');txt(r,x,850,sub,21,MUTED)
save(r,'03-background-jobs')
# Minimal copy-paste sample: its image comes directly from the CLI.
source=(SOURCE/'scenes/first-app.d2').read_text()
(P/'first-app.d2').write_text(source)
subprocess.run([str(BIN),'render','--theme','clean-light','--readable',str(P/'first-app.d2'),str(P/'first-app')],check=True)
r=base(960,'YOUR FIRST DIAGRAM','A small text file becomes a system map.','D2 names the components and their connections. iso-topology draws the diagram.')
el('rect',{'x':64,'y':250,'width':600,'height':550,'rx':18,'fill':'#16263E'},r)
txt(r,100,300,'app.d2',21,'#9FB8D6','600',family='Menlo, monospace')
for i,line in enumerate(source.splitlines()):txt(r,100,355+i*44,line,21,'#E6EEFA',family='Menlo, monospace')
embed(r,'first-app',700,250,850,550)
txt(r,64,870,'isotopo render --theme clean-light --readable app.d2 ./out',24,INK,family='Menlo, monospace')
txt(r,64,920,'Open out/topology.html to view the result. Use out/topology.svg in your docs.',23,MUTED)
save(r,'02-text-to-diagram')

# Exercise the documented edit through the same renderer, even though the figure
# uses explicit placement to explain its topology.
subprocess.run([str(BIN), "render", "--theme", "clean-light", "--readable",
                str(SOURCE / "scenes/first-app-updated.d2"),
                str(P / "first-app-updated")], check=True)
