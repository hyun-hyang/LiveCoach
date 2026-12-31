// Storage project. Deploy as owner. Keep script properties and edit access private.
const FOLDER_ID = 'YOUR_FOLDER_ID';
const props = PropertiesService.getScriptProperties();
const cache = CacheService.getScriptCache();

function setup() {
  const owner = Session.getEffectiveUser().getEmail();
  if (!owner || owner !== Session.getActiveUser().getEmail()) throw Error('계정 확인 실패');
  const root = DriveApp.getFolderById(FOLDER_ID);
  if (root.getSharingAccess() !== DriveApp.Access.PRIVATE ||
      root.getViewers().length || root.getEditors().some(u => u.getEmail() !== owner))
    throw Error('공유하지 않은 개인 폴더를 지정하세요.');
  if (!props.getProperty('BRIDGE_SECRET'))
    props.setProperty('BRIDGE_SECRET', Utilities.getUuid()+Utilities.getUuid());
  if (!props.getProperty('MEMBERS')) props.setProperty('MEMBERS',owner);
  props.deleteProperty('active');
}

function invited_(email) {
  return typeof email==='string' && !!email &&
    (props.getProperty('MEMBERS')||'').toLowerCase().split(/[\s,]+/).includes(email);
}

function member_(p) {
  if (!p.secret || props.getProperty('BRIDGE_SECRET')!==p.secret || !invited_(p.email))
    return 'denied';
  const slot = 'member:'+p.email;
  let user = JSON.parse(props.getProperty(slot));
  if (p.action==='unreview') {
    if (!user) return 'empty';
    delete user.reader;
    delete user.readUntil;
    props.setProperty(slot,JSON.stringify(user));
    return 'disconnected';
  }
  if (p.action==='approve' || p.action==='allowReview') {
    if (typeof p.id!=='string' || !/^[a-f0-9]{32}$/.test(p.id)) return 'invalid';
    const pending = JSON.parse(cache.get(p.id));
    if (!pending || pending.read!==(p.action==='allowReview') || pending.until<=Date.now()) return 'expired';
    cache.remove(p.id);
    if (pending.read) {
      if (!user) return 'empty';
      user.reader=pending.key;
      user.readUntil=Date.now()+21600000;
      props.setProperty(slot,JSON.stringify(user));
      return 'connected';
    }
    const all=props.getProperties();
    if (Object.keys(all).some(k=>k.startsWith('member:') && JSON.parse(all[k]).key===pending.key))
      return 'expired';
    if (!user) {
      const folder = DriveApp.getFolderById(FOLDER_ID).createFolder('player-'+Utilities.getUuid());
      user = {folder:folder.getId()};
    }
    user.key=pending.key;
    user.until=Date.now()+21600000;
    props.setProperty(slot,JSON.stringify(user));
    return 'approved';
  }
  if (!user) return 'empty';
  if (p.action==='revoke') {
    delete user.key;
    delete user.until;
    props.setProperty(slot,JSON.stringify(user));
    return 'closed';
  }
  if (p.action==='latest') {
    const folder = DriveApp.getFolderById(user.folder);
    const files = folder.getFilesByType(MimeType.PLAIN_TEXT);
    let latest=null;
    while (files.hasNext()) {
      const f=files.next();
      if (/^LiveCoach \d{8}-\d{6}-\d+\.txt$/.test(f.getName()) &&
          (!latest || f.getDateCreated()>latest.getDateCreated())) latest=f;
    }
    if (!latest) return 'empty';
    return JSON.stringify({name:latest.getName(),report:latest.getBlob().getDataAsString('UTF-8')});
  }
  return 'invalid';
}

function handle_(p) {
  if (['approve','revoke','latest','allowReview','unreview'].includes(p.action)) return member_(p);
  if (typeof p.key !== 'string' || !/^[a-f0-9]{64}$/.test(p.key)) return 'denied';
  const key = Utilities.base64Encode(Utilities.computeDigest(Utilities.DigestAlgorithm.SHA_256,p.key));
  if (p.action==='review' || p.action==='chunk') return review_(p,key);
  if (p.action === 'pair' || p.action==='pairReview') {
    const id = Utilities.getUuid().replace(/-/g,'');
    cache.put(id,JSON.stringify({key,read:p.action==='pairReview',until:Date.now()+180000}),180);
    return id;
  }
  // Small invitation list. Never route by an email or folder supplied by a PC.
  const users=props.getProperties();
  const slot=Object.keys(users).find(k=>k.startsWith('member:') &&
    invited_(k.slice(7)) && JSON.parse(users[k]).key===key);
  if (!slot) return 'denied';
  const current=JSON.parse(users[slot]);
  if (current.until<=Date.now()) return 'denied';
  if (p.action==='status') return String(current.until-Date.now());
  if (p.action==='close') {
    delete current.key;
    delete current.until;
    props.setProperty(slot,JSON.stringify(current));
    return 'closed';
  }
  if (!/^\d{8}-\d{6}-\d+$/.test(p.match)) return 'invalid';
  const name = 'LiveCoach ' + p.match;
  if (p.action === 'report' && typeof p.report === 'string' &&
      p.report.startsWith('LiveCoach | ') && p.report.length <= 50000) {
    DriveApp.getFolderById(current.folder).createFile(name+'.txt',p.report,MimeType.PLAIN_TEXT);
    return 'saved';
  }
  if (p.action !== 'video' || !/^game_\d+_\d+\.mp4$/.test(p.file) ||
      !Number.isSafeInteger(p.size) || p.size <= 0 || p.size > 8589934592) return 'invalid';
  const response = UrlFetchApp.fetch('https://www.googleapis.com/upload/drive/v3/files?uploadType=resumable',{
    method:'post',contentType:'application/json',followRedirects:false,muteHttpExceptions:true,
    headers:{Authorization:'Bearer '+ScriptApp.getOAuthToken(),
      'X-Upload-Content-Type':'video/mp4','X-Upload-Content-Length':String(p.size)},
    payload:JSON.stringify({name:name+' '+p.file,parents:[current.folder],mimeType:'video/mp4'})
  });
  const h = response.getHeaders();
  return response.getResponseCode() === 200 ? (h.Location || h.location || 'failed') : 'failed';
}

function doPost(e) {
  const lock = LockService.getScriptLock();
  try {
    if (e.postData.contents.length > 64000) return ContentService.createTextOutput('invalid');
    const p=JSON.parse(e.postData.contents);
    if (!['review','chunk'].includes(p.action) && !lock.tryLock(5000)) return ContentService.createTextOutput('busy');
    return ContentService.createTextOutput(handle_(p));
  } catch (_) { return ContentService.createTextOutput('failed'); }
  finally { if (lock.hasLock()) lock.releaseLock(); }
}

// A read grant is independent from the recorder session. Only the latest
// match in the approved member's folder is visible, never a client-selected ID.
function review_(p,key) {
  const all=props.getProperties();
  const slot=Object.keys(all).find(k=>k.startsWith('member:') &&
    invited_(k.slice(7)) && JSON.parse(all[k]).reader===key);
  if (!slot) return 'denied';
  const user=JSON.parse(all[slot]);
  if (!(user.readUntil>Date.now())) return 'denied';
  const it=DriveApp.getFolderById(user.folder).getFiles();
  let match='', report=null, videos=[];
  while(it.hasNext()){
    const f=it.next();
    const m=/^LiveCoach (\d{8}-\d{6}-\d+)(\.txt| game_\d+_\d+\.mp4)$/.exec(f.getName());
    if (!m || m[1]<match) continue;
    if (m[1]>match) {match=m[1]; report=null; videos=[];}
    if (m[2]==='.txt' && f.getMimeType()===MimeType.PLAIN_TEXT && f.getSize()<200000) report=f;
    if (m[2]!=='.txt' && f.getMimeType()==='video/mp4') videos.push(f);
  }
  if(!match) return 'empty';
  if(p.action==='review') return JSON.stringify({
    match,report:report?report.getBlob().getDataAsString('UTF-8'):null,
    videos:videos.map(f=>({name:f.getName(),size:f.getSize(),version:f.getLastUpdated().getTime()}))
  });
  const f=videos.find(v=>v.getName()===p.name && v.getLastUpdated().getTime()===p.version);
  const start=p.offset;
  if(!f || !Number.isSafeInteger(start) || start<0 || start>=f.getSize()) return 'invalid';
  const end=Math.min(f.getSize(),start+4194304)-1;
  const response=UrlFetchApp.fetch('https://www.googleapis.com/drive/v3/files/'+encodeURIComponent(f.getId())+'?alt=media',{
    headers:{Authorization:'Bearer '+ScriptApp.getOAuthToken(),Range:'bytes='+start+'-'+end},
    muteHttpExceptions:true,followRedirects:false
  });
  const headers=response.getHeaders();
  if(response.getResponseCode()!==206 ||
     (headers['Content-Range']||headers['content-range'])!=='bytes '+start+'-'+end+'/'+f.getSize()) return 'failed';
  return Utilities.base64Encode(response.getContent());
}
