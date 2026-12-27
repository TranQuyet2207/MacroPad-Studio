"""Run in a disposable Linux environment. Never starts Windows input or power APIs."""
import json, os, sys, subprocess, tempfile, struct, pathlib, time
from playwright.sync_api import sync_playwright, expect
assert sys.platform.startswith("linux")
base=pathlib.Path(__file__).resolve().parents[1]
os.chdir(base)
with tempfile.TemporaryDirectory() as tmp, sync_playwright() as pw:
    host=str(pathlib.Path(tmp)/'studio')
    subprocess.run(['go','build','-buildvcs=false','-o',host,'.'],check=True)
    env=dict(os.environ,XDG_CONFIG_HOME=tmp)
    api=subprocess.Popen([host],stdout=subprocess.PIPE,env=env)
    try:
        url=api.stdout.readline().decode().strip()
        assert url.startswith('http://127.0.0.1:')
        b=pw.chromium.launch(executable_path=os.getenv("CHROME_BIN") or None)
        t=b.new_page(viewport={'width':1380,'height':850})
        t.set_default_timeout(3500)
        errors=[]
        t.on('pageerror',lambda e: errors.append(str(e)))
        t.on('dialog',lambda d:d.accept())
        t.goto(url)
        def el(s):return t.locator(s)
        def cmd(s):return el('[data-cmd="'+s+'"]').first
        def click(s):cmd(s).click()
        def save():
            click("save")
            expect(cmd('save')).to_have_text('Đã lưu')
        el('#keyname').wait_for()
        assert el('.key').count()==6
        for k in range(1,7):
            click('key:'+str(k))
            assert el('.key.sel').get_attribute('data-key')==str(k)
            assert el('#keyname').count()==int(k!=1)
        click('pause');el('#status').filter(has_text='Paused').wait_for()
        click('pause')
        click('nav:profiles');click('new')
        el('#pname').fill('Temporary')
        el('#rules').fill('domain:example.com\nurl:https://example.org/foo/')
        click('duplicate');click('delete')
        el('.list button',).filter(has_text='Temporary').click()
        click('edit:3');el('#keyname').fill('Demo')
        click('record:0');t.keyboard.press('Control+Shift+K')
        assert el('[data-value="0"]').input_value()=='Ctrl+Shift+K'
        click('gesture:Long');click('add');el('[data-type="0"]').select_option('text')
        el('textarea').fill('Xin chào');el('#hold').fill('750')
        click('add');el('[data-type="1"]').select_option('delay')
        click('move:1');click('remove:0')
        click('gesture:Double');click('add');click('test')
        el('#toast').filter(has_text='cú pháp').wait_for()
        click('lock');click('theme');assert el('html').get_attribute('class')=='dark'
        click('undo');assert el('html').get_attribute('class')!='dark'
        click('redo');save();t.reload();el('#keyname').wait_for();click('key:3')
        assert el('#keyname').input_value()=='Demo'
        assert el('html').get_attribute('class')=='dark'
        click('nav:profiles')
        with t.expect_download() as download:click('exportProfile')
        single=download.value.path()
        assert json.loads(single.read_text())['Profile']['Name']=='Temporary'
        click('nav:settings');el('#port').fill('COM17')
        with t.expect_download() as download:click('export')
        file=download.value.path()
        assert json.loads(file.read_text())['Port']=='COM17'
        click('restore');expect(el('#port')).to_have_value('');save()
        el('#upload').set_input_files(file);expect(el('#port')).to_have_value('COM17')
        save();click('nav:profiles');el('.list button').filter(has_text='Temporary').click();click('delete');save()
        el('#upload').set_input_files(single);el('.list button').filter(has_text='Temporary').wait_for();save()
        click('nav:actions');el('#search').fill('mute')
        assert el('.library button:visible').count()==1
        el('.library button:visible').drag_to(el('[data-key="5"]'))
        assert el('#keyname').input_value()=='Mute'
        click('nav:actions');click('assign:0');click('key:6')
        el('#repeat').check();el('#interval').fill('170');save()
        click('nav:diagnostics');click('reconnect')
        assert 'Disconnected' in el('#report').inner_text()
        origin=pathlib.Path('scripts/origin.txt').read_text().strip()
        native=subprocess.Popen([host,origin],stdin=subprocess.PIPE,stdout=subprocess.PIPE,env=env)
        payload=json.dumps(dict(Browser='chrome.exe',Window=1,ID=2,Origin='https://example.com',Path='/')).encode()
        out,_=native.communicate(struct.pack('<I',len(payload))+payload,timeout=5)
        assert out==b'\x02\0\0\0{}'
        el('#report .line').filter(has_text='Browser Extension').filter(has_text='Connected').wait_for(timeout=1100)
        t.wait_for_timeout(1700)
        assert 'Disconnected' in el('#report .line').nth(3).inner_text()
        click('nav:device');click('theme')
        for width in (390,800,1024,1380):
            t.set_viewport_size({'width':width,'height':850})
            for pg in ('actions','diagnostics','settings','profiles','device'):
                click('nav:'+pg)
                assert t.evaluate('document.documentElement.scrollWidth<=innerWidth'), (width,pg)
        # Explicit UI-only simulation after all backend interactions are finished.
        def fake_key(r):
            original=r.fetch()
            state=original.json()
            state['Down']=[False,False,False,False,True,False]
            r.fulfill(response=original,json=state)
        t.route('**/state',fake_key)
        expect(el('.key.pressed')).to_have_attribute('data-key','5')
        t.unroute('**/state')
        expect(el('.key.pressed')).to_have_count(0)
        assert not errors,errors
        print('OK: Chromium + local API, JSON, controls, reload, safe mode, native stdio, timeout, responsive')
        b.close()
    finally:
        api.terminate()
        api.wait()
