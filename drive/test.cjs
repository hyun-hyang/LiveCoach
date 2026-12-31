const assert=require('node:assert/strict')
const fs=require('node:fs'),vm=require('node:vm'),crypto=require('node:crypto')
const props=new Map(),cache=new Map(),folders=new Map(),uploads=[]
const propertyStore=m=>({getProperty:k=>m.get(k)??null,getProperties:()=>Object.fromEntries(m),
  setProperty:(k,v)=>m.set(k,v),deleteProperty:k=>m.delete(k)})
function folder(id){
  const files=[]
  const result={
    getId:()=>id,getSharingAccess:()=>0,getViewers:()=>[],getEditors:()=>[],
    createFolder:folder,createFile:(name,body)=>files.push({getName:()=>name,getBlob:()=>({getDataAsString:()=>body}),getDateCreated:()=>files.length}),
    getFilesByType:()=>{let i=0;return {hasNext:()=>i<files.length,next:()=>files[i++]}}
  }
  folders.set(id,result)
  return result
}
folder('YOUR_FOLDER_ID')
const account=getEmail=>({getActiveUser:()=>({getEmail}),getEffectiveUser:()=>({getEmail})})
function load(file,services){
 const ctx=vm.createContext(services)
 vm.runInContext(fs.readFileSync(__dirname+'/'+file,'utf8'),ctx)
 return ctx
}
const storage=load('Code.gs',{
 Session:account(()=>'owner@example.org'),
 LockService:{getScriptLock:()=>({tryLock:()=>true,hasLock:()=>true,releaseLock(){}})},
 PropertiesService:{getScriptProperties:()=>propertyStore(props)},
 CacheService:{getScriptCache:()=>({get:k=>cache.get(k)??null,put:(k,v)=>cache.set(k,v),remove:k=>cache.delete(k)})},
 DriveApp:{Access:{PRIVATE:0},getFolderById:id=>folders.get(id)},
 ScriptApp:{getOAuthToken:()=>'mock'},
 UrlFetchApp:{fetch:(url,opts)=>{
    uploads.push(JSON.parse(opts.payload).parents[0])
    return {getHeaders:()=>({Location:'upload'}),getResponseCode:()=>opts.headers.Authorization==='Bearer mock'?200:403}
 }},
 Utilities:{getUuid:crypto.randomUUID,computeDigest:(_,k)=>crypto.createHash('sha256').update(k).digest(),base64Encode:k=>k.toString('base64'),DigestAlgorithm:{}},
 ContentService:{createTextOutput:v=>v},MimeType:{PLAIN_TEXT:'text/plain'}
})
storage.setup()
const a='a@example.org',b='b@example.org'
props.set('MEMBERS',a+', '+b)
const phoneProps=new Map([['BRIDGE_SECRET',props.get('BRIDGE_SECRET')],['STORAGE_URL','https://script.google.com/macros/s/test/exec']])
const post=contents=>storage.doPost({postData:{contents}})
let email='guest@example.org'
const phone=load('phone/Code.gs',{
 Session:account(()=>email),
 PropertiesService:{getScriptProperties:()=>propertyStore(phoneProps)},
 UrlFetchApp:{fetch:(_,opts)=>({getContentText:()=>post(opts.payload)})}
})
const pc=(action,user,more={})=>post(JSON.stringify({action,key:user.repeat(64),match:'20261225-123456-123',file:'game_001_000.mp4',size:500,report:'LiveCoach | '+user,...more}))
const id=pc('pair','a')
phone.mobile('approve',id)
assert.equal(pc('status','a'),'denied')
assert.equal(pc('approve','a',{id,email:a}),'denied')
email=a
phone.mobile('approve',id)
assert.ok(+pc('status','a')>0)
email=b
phone.mobile('approve',id)
assert.equal(phone.mobile('latest').report,undefined)
phone.mobile('approve',pc('pair','b'))
const user=x=>JSON.parse(props.get('member:'+x))
assert.notEqual(user(a).folder,user(b).folder)
assert.equal(pc('report','a',{email:b,folder:user(b).folder}),'saved')
assert.equal(pc('report','b'),'saved')
assert.equal(pc('video','a',{folder:user(b).folder}),'upload')
assert.equal(pc('video','b'),'upload')
assert.deepEqual(uploads,[user(a).folder,user(b).folder])
assert.equal(phone.mobile('latest').report,'LiveCoach | b')
email=a
assert.equal(phone.mobile('latest').report,'LiveCoach | a')
phone.mobile('approve',pc('pair','c'))
assert.equal(pc('video','a'),'denied')
assert.ok(+pc('status','b')>0)
assert.ok(+pc('status','c')>0)
assert.equal(pc('close','a'),'denied')
phone.mobile('revoke')
assert.equal(pc('report','c'),'denied')
assert.equal(pc('close','b'),'closed')
const expired=pc('pair','d')
cache.set(expired,JSON.stringify({key:'test',until:0}))
phone.mobile('approve',expired)
assert.equal(pc('status','d'),'denied')
phone.mobile('approve',pc('pair','e'))
props.set('member:'+a,JSON.stringify({...user(a),until:0}))
assert.equal(pc('report','e'),'denied')
phone.mobile('approve',pc('pair','f'))
props.set('MEMBERS',b)
assert.equal(pc('video','f'),'denied')
assert.equal(phone.mobile('latest').report,undefined)
assert.ok(!require('./phone/appsscript.json').oauthScopes.some(x=>x.includes('drive')))
console.log('PASS: identity, private reports, upload routing, replacement, expiry, removal, revocation')

// Optional synthetic Drive backend used only by review/test_mcp.py.
if (process.argv[2]) {
  const clip=fs.readFileSync(process.argv[2])
  const name='LiveCoach 20261225-123456-123 game_001_000.mp4'
  const files=[
    {getName:()=>name,getId:()=>'fixture',getSize:()=>clip.length,getLastUpdated:()=>new Date(1000),getMimeType:()=>'video/mp4'},
    {getName:()=>name.split(' game_')[0]+'.txt',getMimeType:()=>'text/plain',getSize:()=>15,getBlob:()=>({getDataAsString:()=>'LiveCoach | b'})}
  ]
  folders.get(user(b).folder).getFiles=()=>{
    let i=0
    return {hasNext:()=>i<files.length,next:()=>files[i++]}
  }
  storage.UrlFetchApp.fetch=(url,opts)=>{
    assert.ok(url.endsWith('/fixture?alt=media'))
    const [lo,hi]=opts.headers.Range.slice(6).split('-').map(Number)
    return {getResponseCode:()=>206,getHeaders:()=>({'Content-Range':'bytes '+lo+'-'+hi+'/'+clip.length}),
      getContent:()=>clip.subarray(lo,hi+1)}
  }
  email=b
  assert.equal(pc('review','a'),'denied')
  assert.equal(pc('chunk','a',{name,version:1000,offset:0}),'denied')
  const pair=pc('pairReview','9')
  phone.mobile('approve',pair)
  assert.equal(pc('status','9'),'denied')
  phone.mobile('allowReview',pair)
  assert.equal(pc('video','9'),'denied')
  assert.equal(pc('chunk','9',{name:'other.mp4',version:1000,offset:0}),'invalid')
  phone.mobile('unreview')
  assert.equal(pc('review','9'),'denied')
  require('node:readline').createInterface({input:process.stdin}).on('line',line=>{
    const p=JSON.parse(line)
    if(p.mockApprove) {phone.mobile('allowReview',p.mockApprove);console.log('ok')}
    else console.log(post(line))
  })
}
