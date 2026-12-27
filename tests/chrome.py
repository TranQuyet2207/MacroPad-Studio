"""Chrome for Testing on Linux. Disposable profile + synthetic, intercepted URLs only."""
import os,sys,tempfile,subprocess,pathlib,json,time
from playwright.sync_api import sync_playwright
assert sys.platform.startswith('linux')
base=pathlib.Path(__file__).resolve().parents[1]
os.chdir(base)
with tempfile.TemporaryDirectory() as tmp,sync_playwright() as pw:
    d=pathlib.Path(tmp)
    cfg=d/'cfg'
    ext=base/'browser-extension'
    host=d/'studio'
    env=dict(os.environ,HOME=tmp,XDG_CONFIG_HOME=str(cfg))
    subprocess.run(['go','build','-buildvcs=false','-o',host,'.'],check=True)
    api=subprocess.Popen([host],env=env,stdout=subprocess.PIPE)
    url=api.stdout.readline().decode().strip()
    try:
        wrapper=d/'bridge'
        wrapper.write_text("""#!/usr/bin/env python3
import subprocess,struct,sys,json,pathlib
root=pathlib.Path(__file__).parent
host=subprocess.Popen([str(root/'studio')]+sys.argv[1:],stdin=subprocess.PIPE,stdout=sys.stdout)
while True:
    h=sys.stdin.buffer.read(4)
    if len(h)!=4:break
    body=sys.stdin.buffer.read(struct.unpack('<I',h)[0])
    t=json.loads(body)
    assert '?' not in t['Path'] and '#' not in t['Path']
    if t['Origin'] in ['https://chatgpt.com','https://www.tinkercad.com']:
        (root/'result').write_text(t['Origin']+t['Path'])
    host.stdin.write(h+body)
    host.stdin.flush()
""")
        wrapper.chmod(0o700)
        for name in ('google-chrome','google-chrome-for-testing','chromium'):
            folder=cfg/name/'NativeMessagingHosts'
            folder.mkdir(parents=True)
            manifest=dict(name='studio.macropad.bridge',type='stdio',path=str(wrapper),description='test',allowed_origins=[(base/'scripts/origin.txt').read_text()])
            (folder/'studio.macropad.bridge.json').write_text(json.dumps(manifest))
        c=pw.chromium.launch_persistent_context(str(d/'user'),env=env,headless=True,executable_path=os.environ['CHROME_FULL'],ignore_default_args=['--disable-extensions'],args=['--headless=new','--disable-extensions-except='+str(ext),'--load-extension='+str(ext)])
        c.route('https://**/*',lambda r:r.fulfill(body='<title>Test</title>',content_type='text/html'))
        def wait(v):
            for i in range(60):
                if (d/'result').exists() and (d/'result').read_text()==v:return
                time.sleep(.1)
            raise RuntimeError([x.url for x in c.service_workers],(d/'result').exists())
        a=c.pages[0];a.goto('https://chatgpt.com/c/a?dummy=yes#test');a.bring_to_front()
        wait('https://chatgpt.com/c/a')
        b=c.new_page();b.goto('https://www.tinkercad.com/design');b.bring_to_front()
        wait('https://www.tinkercad.com/design')
        a.bring_to_front();wait('https://chatgpt.com/c/a')
        a.evaluate("history.pushState(null,'','/c/b?synthetic=1#abc')");wait('https://chatgpt.com/c/b')
        a.goto(url);a.locator('[data-cmd="nav:diagnostics"]').click()
        a.locator('#report .line').filter(has_text='Browser Extension').filter(has_text='Connected').wait_for(timeout=3500)
        c.close()
        print("OK: Chrome MV3 + native host + local API, synthetic navigation and active tab")
    finally:
        api.terminate();api.wait()
