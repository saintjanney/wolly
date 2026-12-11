#!/usr/bin/env python3
"""Real three-surface publishing smoke. Requires a FRESH disposable test database."""
import os,secrets,signal,subprocess,tempfile,time,urllib.request
from pathlib import Path
root=Path(__file__).resolve().parents[1]
dsn=os.environ.get('WOLLY_TEST_DATABASE_URL')
if not dsn:raise SystemExit('Set WOLLY_TEST_DATABASE_URL to a fresh disposable database, never a development database.')
processes=[]
with tempfile.TemporaryDirectory(prefix='wolly-publishing-smoke-') as tmp:
 env={**os.environ,'GOCACHE':os.environ.get('GOCACHE','/tmp/wolly-go-cache'),'WOLLY_DATABASE_URL':dsn,'WOLLY_AUTH_SECRET':secrets.token_hex(32),'WOLLY_DEV_EMAIL_OUTBOX':tmp+'/email','WOLLY_HTTP_ADDRESS':'127.0.0.1:18084','WOLLY_API_ORIGIN':'http://127.0.0.1:18084','WOLLY_BACKOFFICE_ORIGIN':'http://localhost:18402','WOLLY_STAFF_ROOT_EMAIL':'publishing-'+secrets.token_hex(6)+'@example.com','WOLLY_PUBLISHING_ENABLED':'1','WOLLY_CONVERTER_PATH':str(root/'services/converter/lib/cli.js'),'WOLLY_SMOKE_EMAIL_DIR':tmp+'/email','WOLLY_SMOKE_TMP':tmp}
 subprocess.run(['npm','run','build','--workspace','@wolly/converter'],cwd=root,env=env,check=True)
 subprocess.run(['go','run','./cmd/migrate'],cwd=root/'backend/go',env=env,check=True)
 for name in ['api','worker']:subprocess.run(['go','build','-o',tmp+'/'+name,'./cmd/'+name],cwd=root/'backend/go',env=env,check=True)
 subprocess.run(['go','run','./cmd/staff-invite','-email',env['WOLLY_STAFF_ROOT_EMAIL']],cwd=root/'backend/go',env=env,check=True)
 with open(tmp+'/servers.log','w+') as log:
  try:
   for name in ['api','worker']:processes.append(subprocess.Popen([tmp+'/'+name],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True))
   for app,port in [('creator-hub',18401),('backoffice',18402),('storefront',18400)]:
    mode='dev' if app=='storefront' and os.environ.get('WOLLY_SMOKE_READER_DEV')=='1' else 'start'
    process=subprocess.Popen(['npm','exec','--workspace','@wolly/'+app,'--','next',mode,'--port',str(port)],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True);processes.append(process)
    for _ in range(120):
     try:
      with urllib.request.urlopen('http://localhost:'+str(port)+'/api/v1/health/live',timeout=3) as response:
       if response.status==200:break
     except OSError:pass
     if process.poll() is not None:raise RuntimeError(app+' exited before readiness')
     time.sleep(.1)
    else:raise RuntimeError(app+' startup timed out')
   subprocess.run(['node','scripts/smoke-publishing-ui.cjs'],cwd=root,env=env,check=True)
  except Exception:
   log.flush();log.seek(0);print(log.read()[-4000:]);raise
  finally:
   for process in processes:
    if process.poll() is None:
     os.killpg(process.pid,signal.SIGTERM)
     try:process.wait(timeout=5)
     except subprocess.TimeoutExpired:os.killpg(process.pid,signal.SIGKILL);process.wait()
