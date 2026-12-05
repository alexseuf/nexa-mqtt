import json, pathlib, re, tkinter as tk
from tkinter import simpledialog, messagebox, filedialog
import urllib.request
import asyncio
try:
    import websockets
except ImportError:
    websockets = None

async def install(url, token, prefix, slug, template):
    endpoint = re.sub(r'^http', 'ws', url.rstrip('/')) + '/api/websocket'
    async with websockets.connect(endpoint, max_size=16*1024*1024) as ws:
        await ws.recv()
        await ws.send(json.dumps(dict(type='auth', access_token=token)))
        if json.loads(await ws.recv()).get('type') != 'auth_ok':
            raise RuntimeError('Authentication failed')
        counter = 0
        async def call(kind, **kwargs):
            nonlocal counter
            counter += 1
            await ws.send(json.dumps(dict(id=counter,type=kind,**kwargs)))
            while True:
                result = json.loads(await ws.recv())
                if result.get('id') == counter:
                    if not result.get('success'):
                        raise RuntimeError(str(result.get('error')))
                    return result.get('result')
        states = await call('get_states')
        ids = {x['entity_id'] for x in states}
        if 'sensor.'+prefix+'_soc' not in ids:
            raise RuntimeError('NEXA SoC entity not found; check prefix')
        config = json.loads(template.replace('__NEXA_PREFIX__',prefix).replace('/nexa-2000/', '/'+slug+'/'))
        dashboards = await call('lovelace/dashboards/list')
        if any(d.get('url_path') == slug for d in dashboards):
            raise RuntimeError('Dashboard already exists; choose a different URL path')
        await call('lovelace/dashboards/create', url_path=slug,title='NEXA 2000',icon='mdi:battery',show_in_sidebar=True,require_admin=False,mode='storage')
        await call('lovelace/config/save',url_path=slug,config=config)

def main():
    root=tk.Tk(); root.withdraw()
    if websockets is None:
        messagebox.showerror('Dependency','Install websockets: python -m pip install websockets'); return
    url=simpledialog.askstring('Home Assistant','Home Assistant URL',initialvalue='http://homeassistant.local:8123')
    if not url: return
    token=simpledialog.askstring('Home Assistant','Long-lived access token (admin)',show='*')
    if not token: return
    try:
        req=urllib.request.Request(url.rstrip('/')+'/api/states',headers={'Authorization':'Bearer '+token})
        with urllib.request.urlopen(req,timeout=15) as response:
            states=json.load(response)
        prefixes=[x['entity_id'][7:-4] for x in states if re.fullmatch(r'sensor\.[a-z0-9_]+_soc',x['entity_id'])]
        ids={x['entity_id'] for x in states}
        prefixes=[p for p in prefixes if 'sensor.'+p+'_solar_power' in ids and 'sensor.'+p+'_number_of_batteries' in ids]
        prefix=simpledialog.askstring('NEXA','Select entity prefix: '+', '.join(prefixes),initialvalue=prefixes[0] if len(prefixes)==1 else '')
        if not prefix or not re.fullmatch(r'[a-z0-9_]+',prefix): return
        slug=simpledialog.askstring('Dashboard','New dashboard URL path',initialvalue='nexa-2000')
        if not slug or not re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)+',slug): return
        template=pathlib.Path(__file__).with_name('dashboard.json').read_text(encoding='utf-8')
        if not messagebox.askyesno('Install','Create new dashboard '+slug+'? Existing dashboards will not be overwritten.'): return
        asyncio.run(install(url,token,prefix,slug,template))
        messagebox.showinfo('Success','Dashboard created: '+url.rstrip('/')+'/'+slug)
    except Exception as e:
        messagebox.showerror('Installation error',str(e))
if __name__=='__main__': main()
