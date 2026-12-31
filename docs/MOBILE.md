# PC에서 복기하고 폰에서 이어보기

도메인 없이 Mac 한 대에서 시작하려면 [iMac 로컬 복기](IMAC.md)를 사용한다. 아래는 별도 HTTPS 주소로 PC와 폰을 연결할 때의 절차다.

서버를 설정하지 않으면 녹화와 복기는 PC에서만 이뤄진다. 서버를 켜면 경기 중 4 MiB 단위로 원본이 전송된다. 채팅과 알림도 포함될 수 있다. 60초 테스트 녹화는 제외한다. 경기 중 시청 기능은 없다.

## 연구실 iMac

Go 1.24.4 이상으로 저장소의 recorder 폴더에서 실행한다. 예시는 zsh 기준이다. 업로드 전용 키와 열람 암호는 서로 다른 무작위 문자열을 사용한다.

```sh
read -rs 'LIVECOACH_UPLOAD?업로드 키 (24자 이상) '
read -rs 'LIVECOACH_VIEW?열람 암호 (12자 이상) '
export LIVECOACH_UPLOAD LIVECOACH_VIEW
go run ./cmd/phone
```

서버 주소는 이 Mac의 127.0.0.1:8173이다. PC와 폰에서 접근 가능한 개인 HTTPS 주소의 루트를 이 포트로 연결한다. 연구실 네트워크에서 허용된 TLS 역방향 프록시를 사용하고 Authorization, Range, PUT, POST를 전달한다. 요청 본문은 16 MiB까지 허용한다. 외부에 평문 HTTP를 열지 않는다. Mac이 잠들거나 서버를 종료하면 접속할 수 없다.

## PC방 Windows

README의 빌드 절차로 만든 콘솔 실행 파일에서 자동 녹화를 시작한다. PowerShell 세션에만 키를 넣고 실행 직후 프로세스가 끝나면 지운다. 아래 도메인은 본인의 HTTPS 주소로 바꾼다.

```powershell
$env:LIVECOACH_SERVER = 'https://coach.example.org'
$env:LIVECOACH_UPLOAD = [Net.NetworkCredential]::new('', (Read-Host '업로드 키' -AsSecureString)).Password
try { .\LiveCoach13.exe --auto } finally { Remove-Item Env:LIVECOACH_UPLOAD, Env:LIVECOACH_SERVER }
```

- 녹화 종료 후 PC의 Videos/LiveCoach 아래 경기 폴더에서 review.html을 열면 바로 복기할 수 있다. 자동 모드는 서버 전송 중에도 다음 경기를 감지한다.
- 서버 전송 완료 후 **서버에서 이어보기**를 누르면 같은 구간이 열린다. 데이터가 모두 도착하기 전에는 대기 화면이 나온다. 서버 화면에서 아이디 coach와 열람 암호로 로그인한다. PC방에서는 개인 정보 보호 창을 사용하고 비밀번호 저장을 거절한 뒤 모든 창을 닫는다. 공용 PC에서는 키 노출 위험이 있으므로 신뢰할 수 없다면 로컬 모드만 사용한다.
- 같은 HTTPS 주소를 폰에서 열고 경기를 선택한다. 서버 화면에서 재생 중 5초마다, 일시정지 시에도 위치를 저장한다. 로컬 HTML만 재생한 위치는 자동 공유되지 않는다. 두 기기에서 동시 재생하면 마지막 저장이 적용된다.
- 종료 후 전송은 최대 90초 기다린다. 전송 실패나 강제 종료 시 PC 원본은 남지만 폰에 경기가 뜨지 않을 수 있다. 중단된 전송은 재시작 시 자동 복구되지 않는다. 서버에서 전송 중이 아닌 .partial 폴더가 쌓이는지 확인한다.

## 코칭 결과 연결

Mac의 ~/LiveCoach-Mobile/경기ID/에 game_*.mp4, match_data.json, timeline.json이 저장된다. 기존 Codex 세션에서 분석한 텍스트를 UTF-8 feedback.txt, 완성 영상을 coach.mp4로 이 폴더에 넣는다. 편집을 끝낸 파일만 옮긴다. 웹 화면이 10초 간격으로 확인한다. 원격 서버 자체는 Codex를 실행하지 않는다. 같은 보관 폴더를 [iMac 로컬 복기](IMAC.md)로 열면 그 Mac에서 분석과 편집을 요청할 수 있다. 외부 푸시 알림은 없다.

서버는 경기 폴더명에 담긴 PC 시각 순으로 최근 10경기를 표시한다. 새 경기 저장 시 더 오래된 경기의 game_*.mp4만 정리하며 로컬 PC 파일, 서버 통계와 코칭 자료는 남긴다. PC 시계를 맞추고 서버 디스크 여유 공간을 확인한다.
