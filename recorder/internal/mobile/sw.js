self.addEventListener('push',event=>{
 const {id,status}=event.data.json()
 if(!/^\d{8}-\d{6}-\d+$/.test(id))return
 const body={done:'피드백과 코칭 영상이 준비됐어요.',stats:'통계 피드백이 준비됐어요.',partial:'피드백 완성 · 영상 편집을 다시 시도해 주세요.',failed:'분석이 중단됐어요. Mac을 확인하세요.'}[status]
 event.waitUntil(self.registration.showNotification('LiveCoach',{body,tag:id,data:{id}}))
})
self.addEventListener('notificationclick',event=>{
 event.notification.close()
 const url=new URL('/#'+event.notification.data.id,self.location.origin)
 event.waitUntil(self.clients.openWindow(url.href))
})
