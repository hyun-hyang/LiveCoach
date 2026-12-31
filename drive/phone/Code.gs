// Separate project. Execute as the visiting Google user. No Drive scope here.
function identity_() {
  const email=Session.getActiveUser().getEmail().trim().toLowerCase();
  if (!email || email!==Session.getEffectiveUser().getEmail().trim().toLowerCase())
    throw Error('본인 Google 계정으로 열어주세요.');
  return email;
}

function doGet(e) {
  const page=HtmlService.createTemplateFromFile('Phone');
  page.email=identity_();
  page.id=/^[a-f0-9]{32}$/.test(e.parameter.pair||'') ? e.parameter.pair : '';
  page.read=e.parameter.mode==='review';
  return page.evaluate().setTitle('LiveCoach').addMetaTag('viewport','width=device-width, initial-scale=1');
}

function mobile(action,id) {
  if (!['approve','revoke','latest','allowReview','unreview'].includes(action)) throw Error('지원하지 않는 요청');
  const cfg=PropertiesService.getScriptProperties();
  const url=cfg.getProperty('STORAGE_URL');
  const secret=cfg.getProperty('BRIDGE_SECRET');
  if (!secret || !/^https:\/\/script\.google\.com\/macros\/s\/[\w-]+\/exec$/.test(url))
    throw Error('설정 확인 필요');
  const payload=JSON.stringify({action,id,secret,email:identity_()});
  const res=UrlFetchApp.fetch(url,{method:'post',contentType:'application/json',payload,muteHttpExceptions:true});
  const value=res.getContentText();
  if (action==='latest' && value.startsWith('{')) return JSON.parse(value);
  return {message:({connected:'Codex 연결 완료. Codex에서 최근 경기를 요청하세요.',disconnected:'Codex 접근을 해제했습니다.',approved:'승인 완료. PC에서 연결을 확인하세요.',closed:'PC 연결을 해제했습니다.',
    denied:'초대된 Google 계정과 서버 설정을 확인하세요.',expired:'이미 사용했거나 만료된 QR입니다.',
    empty:'아직 기록이 없습니다.'})[value] || '요청 실패. 잠시 후 다시 시도하세요.'};
}
