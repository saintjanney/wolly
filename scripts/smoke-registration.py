#!/usr/bin/env python3
"""Real PostgreSQL + development email + built storefront proxy registration smoke test."""
import http.cookiejar,json,os,re,secrets,signal,subprocess,tempfile,time,urllib.request,urllib.error
from pathlib import Path
root=Path(__file__).resolve().parents[1]
dsn=os.environ.get('WOLLY_TEST_DATABASE_URL')
if not dsn:raise SystemExit('Set WOLLY_TEST_DATABASE_URL to an isolated disposable PostgreSQL database.')
app=os.environ.get('WOLLY_SMOKE_WEB_APP','storefront')
if app not in ('storefront','creator-hub'):raise SystemExit('Unsupported account web app')
processes=[]
with tempfile.TemporaryDirectory(prefix='wolly-account-smoke-') as tmp:
 env={**os.environ,'WOLLY_DATABASE_URL':dsn,'WOLLY_AUTH_SECRET':secrets.token_hex(32),'WOLLY_DEV_EMAIL_OUTBOX':tmp+'/email','WOLLY_HTTP_ADDRESS':'127.0.0.1:18081','WOLLY_API_ORIGIN':'http://127.0.0.1:18081'}
 subprocess.run(['go','run','./cmd/migrate'],cwd=root/'backend/go',env=env,check=True)
 binary=tmp+'/api';subprocess.run(['go','build','-o',binary,'./cmd/api'],cwd=root/'backend/go',env=env,check=True)
 log=open(tmp+'/servers.log','w+')
 try:
  processes.append(subprocess.Popen([binary],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True))
  processes.append(subprocess.Popen(['npm','exec','--workspace','@wolly/'+app,'--','next','start','--port','18300'],cwd=root,env=env,stdout=log,stderr=log,start_new_session=True))
  opener=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
  def request(path,body=None,origin='http://localhost:18300'):
   headers={'Accept':'application/json'}
   if body is not None:headers.update({'Content-Type':'application/json','Origin':origin})
   req=urllib.request.Request('http://localhost:18300'+path,data=None if body is None else json.dumps(body).encode(),headers=headers)
   try:
    with opener.open(req,timeout=10) as response:return response.status,response.read()
   except urllib.error.HTTPError as response:return response.code,response.read()
  for _ in range(100):
   try:
    if request('/api/v1/health/live')[0]==200:break
   except OSError:pass
   time.sleep(.1)
  else:raise RuntimeError('startup timeout')
  assert request('/register')[0]==200
  assert request('/sign-in')[0]==200
  payload={'firstName':'Ama','lastName':'Mensah','dateOfBirth':'1995-04-12','email':secrets.token_hex(12)+'@example.com','phoneNumber':'+233241234567','phoneCountry':'GH'}
  assert request('/api/v1/auth/registrations',payload,'https://evil.example')[0]==403
  status,body=request('/api/v1/auth/registrations',payload);assert status==202,(status,body)
  challenge=json.loads(body)['data']['challengeId'];email=Path(tmp+'/email/reader-creator/'+challenge+'.eml')
  for _ in range(100):
   if email.exists():break
   time.sleep(.1)
  code=re.search(r'\b\d{6}\b',email.read_text())[0]
  status,body=request('/api/v1/auth/email-verifications',{'challengeId':challenge,'code':code,'client':'web'});assert status==200,(status,body)
  account=json.loads(body)['data']['account'];assert account['emailVerified'] and not account['creatorEnabled'] and account['readerProfileId']
  assert request('/api/v1/auth/session')[0]==200
  if app=='storefront':
   status,reader=request('/reader');assert status==200 and b'Welcome, ' in reader
   status,store=request('/reader/store');assert status==200 and b'Store opening soon' in store
  assert request('/api/v1/auth/email-verifications',{'challengeId':challenge,'code':code})[0]==422
  assert request('/api/v1/auth/logout',{})[0]==200
  assert request('/api/v1/auth/session')[0]==401
  def adjust(challenge, assignment):
   # Test-only clock adjustments against the explicitly disposable database.
   subprocess.run(['psql',dsn,'-v','ON_ERROR_STOP=1','-c',
       "UPDATE accounts.challenges SET "+assignment+" WHERE id='"+challenge+"'"],check=True,stdout=subprocess.DEVNULL)
  def delivered(challenge):
   mail=Path(tmp+'/email/reader-creator/'+challenge+'.eml')
   for _ in range(100):
    if mail.exists():return re.search(r'\b\d{6}\b',mail.read_text())[0]
    time.sleep(.1)
   raise RuntimeError('email timeout')
  adjust(challenge,"created_at=now()-interval '2 minutes'")
  status,body=request('/api/v1/auth/email-challenges',{'email':payload['email']});assert status==202,(status,body)
  login=json.loads(body)['data']['challengeId'];login_code=delivered(login)
  bad='000000' if login_code!='000000' else '111111'
  status,body=request('/api/v1/auth/email-verifications',{'challengeId':login,'code':bad});assert status==422 and json.loads(body)['error']['code']=='invalid_otp'
  adjust(login,"expires_at=now()-interval '1 second',created_at=now()-interval '2 minutes'")
  status,body=request('/api/v1/auth/email-verifications',{'challengeId':login,'code':login_code});assert status==422 and json.loads(body)['error']['code']=='otp_expired'
  status,body=request('/api/v1/auth/email-resends',{'challengeId':login});assert status==202,(status,body)
  renewed=json.loads(body)['data']['challengeId'];renewed_code=delivered(renewed)
  assert request('/api/v1/auth/email-verifications',{'challengeId':login,'code':login_code})[0]==422
  status,body=request('/api/v1/auth/email-verifications',{'challengeId':renewed,'code':renewed_code,'client':'web'});assert status==200,(status,body)
  assert json.loads(body)['data']['account']['accountId']==account['accountId']
  assert request('/api/v1/auth/session')[0]==200
  assert request('/api/v1/auth/logout',{})[0]==200
  assert request('/api/v1/auth/session')[0]==401
  if os.environ.get('WOLLY_SMOKE_NATIVE')=='1':
   subprocess.run(['dart',str(root/'scripts/smoke-native-accounts.dart')],cwd=root,env={**env,'WOLLY_SMOKE_EMAIL_OUTBOX':tmp+'/email'},check=True)
  print(app+': registration and sign-in passed through the built web proxy: delivery, wrong code, expiry, resend, old-code rejection, same-account cookie session and logout.')
 finally:
  for p in processes:
   if p.poll() is None:
    os.killpg(p.pid,signal.SIGTERM)
    try:p.wait(timeout=5)
    except subprocess.TimeoutExpired:os.killpg(p.pid,signal.SIGKILL);p.wait()
  log.close()
