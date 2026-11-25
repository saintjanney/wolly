#!/usr/bin/env python3
"""Back-office browser + Go + PostgreSQL + private dev-email integration.
Requires a FRESH disposable WOLLY_TEST_DATABASE_URL; never uses the developer DB.
"""
import os,secrets,signal,subprocess,tempfile,time,urllib.request
from pathlib import Path
root=Path(__file__).resolve().parents[1]
dsn=os.environ.get('WOLLY_TEST_DATABASE_URL')
if not dsn:raise SystemExit('Set WOLLY_TEST_DATABASE_URL to a fresh disposable database.')
processes=[]
with tempfile.TemporaryDirectory(prefix='wolly-staff-smoke-') as tmp:
 env={**os.environ,'GOCACHE':os.environ.get('GOCACHE','/tmp/wolly-go-cache'),'WOLLY_DATABASE_URL':dsn,'WOLLY_AUTH_SECRET':secrets.token_hex(32),'WOLLY_DEV_EMAIL_OUTBOX':tmp+'/email','WOLLY_HTTP_ADDRESS':'127.0.0.1:18083','WOLLY_API_ORIGIN':'http://127.0.0.1:18083','WOLLY_BACKOFFICE_ORIGIN':'http://localhost:18302','WOLLY_STAFF_ROOT_EMAIL':'staff-root-'+secrets.token_hex(6)+'@example.com'}
 subprocess.run(['go','run','./cmd/migrate'],cwd=root/'backend/go',env=env,check=True)
 binary=tmp+'/api';subprocess.run(['go','build','-o',binary,'./cmd/api'],cwd=root/'backend/go',env=env,check=True)
 subprocess.run(['go','run','./cmd/staff-invite','-email',env['WOLLY_STAFF_ROOT_EMAIL']],cwd=root/'backend/go',env=env,check=True)
 with open(tmp+'/servers.log','w+') as log:
  try:
   processes.append(subprocess.Popen([binary],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True))
   mode='dev' if os.environ.get('WOLLY_SMOKE_MODE')=='development' else 'start'
   processes.append(subprocess.Popen(['npm','exec','--workspace','@wolly/backoffice','--','next',mode,'--port','18302'],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True))
   for _ in range(120):
    try:
     with urllib.request.urlopen('http://localhost:18302/sign-in',timeout=5) as response:
      if response.status==200:break
    except OSError:pass
    time.sleep(.1)
   else:raise RuntimeError('Back-office startup timed out')
   subprocess.run(['node','scripts/smoke-staff-ui.cjs'],cwd=root,env={**env,'WOLLY_SMOKE_EMAIL_DIR':tmp+'/email'},check=True)
  except Exception:
   log.flush();log.seek(0);print(log.read()[-2000:]);raise
  finally:
   for process in processes:
    if process.poll() is None:
     os.killpg(process.pid,signal.SIGTERM)
     try:process.wait(timeout=5)
     except subprocess.TimeoutExpired:os.killpg(process.pid,signal.SIGKILL);process.wait()
