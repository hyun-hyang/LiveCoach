# 경기 종료 후 iMac 자동 코칭

경기 전송이 끝나면 iMac이 [Codex 앱 서버](https://learn.chatgpt.com/docs/app-server)에서 **롤 피드백 · LiveCoach** 세션을 이어 연다. Codex가 원본 영상의 시간 구간을 직접 선택해 살펴본 뒤 장면과 숙제를 지정한다. 최종 대화 답변은 홈페이지에 표시되고 FFmpeg가 해당 장면으로 한글 자막 영상을 만든다.

## 전용 세션과 이력

- `games/.coach-thread`에는 이 Mac의 세션 ID가 있다. 기록을 다시 열 수 없을 때에는 처리를 중단한다. 분석을 재시도하기 전에 Codex 로그인과 해당 세션을 확인한다. 녹화 프로그램과 코칭 프로그램은 세션이 열린 동안에도 화면 자동화 없이 작동한다.
- `games/.previous-reviews.json`은 이전 대화에서 가져온 경기별 피드백 본문이다. `previous_review` 도구로 이전 본문과 새 경기의 `feedback.txt`를 조회할 수 있다. 이전 대화의 원본 영상은 옮기지 않는다.
- 모든 분할 파일을 열고 원본에서 직접 확인한 장면만 코칭 영상에 사용한다. `analysis.json`의 `views`에 요청 구간과 화면 수가 기록된다. 전용 세션에는 조회한 화면과 이전 피드백, 사용자에게 보여 준 답변이 남을 수 있다. 장기 대화가 요약되더라도 과거 경기 본문은 별도로 조회할 수 있다.
- 앱 서버는 코칭 중에만 표준 입출력으로 실행한다. 경기 영상 조회, 과거 피드백 조회, 코칭 결과 제출만 연결한다. 전용 세션에서 직접 다른 프로젝트 작업을 수행하지 않는 편이 좋다. 수신기에서 연결하는 영상 도구는 자동 코칭 작업 중에만 사용할 수 있다.

## PC방에서 바로 쓰기

이미 전용 Funnel과 백그라운드 수신기를 설정한 iMac은 전원을 켜고 macOS 계정에 로그인해 둔다. 터미널을 열어둘 필요는 없다. Mac을 로그아웃하거나 잠자기 상태로 전환하면 접속이 끊길 수 있다.

1. **폰**에서 개인 Funnel 주소를 연다. 사용자 이름은 `coach`, 암호는 Mac의 `games/.access.json`에 있는 `view` 값이다. 아래 **PC방 연결 코드**를 누른다.
2. **PC**에서 같은 주소 뒤에 `/pc`를 붙여 연다. 10자리 코드를 띄어쓰기 없이 입력하고 **녹화기 다운로드**를 누른다. PC에는 열람 암호나 영구 키를 입력하지 않는다.
3. ZIP 전체를 풀고 **LiveCoach-PC.cmd**를 실행한다. 발급 후 10분 이내에 같은 코드를 한 번 더 입력한다. 실행기가 연결되면 코드는 만료된다. 주소가 들어 있는 ZIP에는 비밀번호와 전송 키가 없다. Windows x64와 Intel Quick Sync가 필요하다.
4. **Connected** 메시지와 QSV 검사 성공을 확인하고 롤을 실행한다. 경기마다 종료 후 자동으로 업로드한다. **Mac 수신 완료**를 확인할 때까지 창을 유지한다. 업로드가 끝나면 PC를 종료해도 Mac이 분석과 편집을 계속한다.
5. 폰에서 피드백과 코칭 영상을 확인한다. iPhone 알림은 홈 화면에 추가한 앱에서 **완료 알림 켜기**를 누른다. 자리를 떠나기 전에 Ctrl+C로 종료하고 폰에서 **PC 연결 해제**를 누른다. 다운로드 파일과 PC에 남은 원본도 확인한다.

코드 하나로 한 대만 연결된다. 연결 후 최대 8시간 동안 새 경기를 보낼 수 있다. Mac 수신기를 재시작하거나 다른 PC를 연결하면 이전 권한이 사라진다. 다시 연결할 때는 폰에서 새 코드를 발급하고 같은 실행기를 열면 된다. 코드가 여덟 번 틀리면 새 코드를 발급한다.

## 이 Mac의 Funnel 관리

사용자 전용 Tailscale 서비스는 시스템 DNS와 라우팅을 변경하지 않는 userspace 모드로 실행한다. 이 Mac에서만 아래 설정으로 상태를 확인한다. 공개 주소를 사용하지 않을 때는 먼저 Funnel을 끈다. 수신기만 종료하면 8173 포트 연결은 남는다.

```sh
T="$HOME/Library/Application Support/LiveCoach/Tailscale"
"$T/bin/tailscale" --socket="$T/ts.sock" funnel status
```

- 공개 중단은 `"$T/bin/tailscale" --socket="$T/ts.sock" funnel --https=443 off`를 실행한다.
- 다시 공개하려면 로컬 수신기의 인증을 확인한 다음 `"$T/bin/tailscale" --socket="$T/ts.sock" funnel --bg --https=443 http://127.0.0.1:8173`을 실행한다.
- 수신기의 로그인 자동 실행을 해제하려면 저장소에서 `python3 imac/background.py stop`을 실행한다. 다시 등록하려면 `python3 imac/background.py install`을 실행한다. 서비스 이름은 `local.livecoach.receiver`와 `local.livecoach.tailscaled`다. 자동 실행 중에는 수동 실행기와 동시에 열 수 없다.
- 배포 주소나 Windows 녹화기를 변경했다면 최신 `dist/LiveCoach-Windows.zip`을 준비하고 `python3 imac/pack_pc.py https://기기명.네트워크명.ts.net`에 실제 주소를 사용한다. `dist/LiveCoach-PC.zip`이 생성된다. 새 주소로 변경한 경우 Windows에서 새 파일을 받는다.
- 전용 Tailscale은 사용자 폴더에 설치한 별도 바이너리다. 업데이트 시에는 해당 폴더의 실행 파일을 갱신한다. 경로, 계정 설정, 상태 파일과 `games/` 내용은 공유하지 않는다.

## 도메인 없이 이 Mac에서 시작하기

1. [준비 절차](IMAC.md#소스에서-준비)를 확인한다. 기존 LiveCoach가 실행 중이면 해당 터미널에서 Ctrl+C로 종료하고 [LiveCoach-Auto.command](../imac/LiveCoach-Auto.command)를 연다. 실행 중에는 터미널 창을 유지한다. 외부 연결은 자동으로 열리지 않는다.
2. Mac에서 [복기 페이지](http://127.0.0.1:8173/)를 연다. 계정은 `coach`다. 터미널에서 `open -e ~/projects/livecoach/games/.access.json`을 실행하면 열람 암호 `view`와 PC용 전송 키 `upload`를 확인할 수 있다. 이 파일을 공유하지 않는다.
3. Finder에서 ⇧⌘G를 누르고 `~/projects/livecoach/games/Inbox`로 이동한다. **LiveCoach로 녹화한 경기 폴더 전체**를 넣는다. 예시는 아래와 같다.

```text
games/Inbox/
  20261231-190000-123/
    match_data.json
    timeline.json
    game_001_000.mp4
    game_001_001.mp4
```

4. 파일 크기와 수정 시간이 15초간 그대로이고 목록과 영상 길이가 기록과 일치하면 분석을 시작한다. 과거 MP4만 있다면 위 형식으로 새 경기 폴더를 만들고 파일명을 맞춘 후 복사를 마친 **마지막에** 빈 파일 `READY`를 그 안에 넣는다. 기록이 없으면 10~20분 사망 횟수 등은 판정할 수 없다. 같은 경기 ID는 다시 등록하지 않는다.
5. 페이지에서 지난 숙제, 경기 평가, 결정적 실수와 다른 선택, 다음 숙제 하나를 확인한다. 텍스트가 먼저 나오고 편집이 끝나면 코칭 영상이 열린다. Mac 알림은 시스템의 알림 허용 설정에 따른다.

자동 모드에 넣는 경기마다 로그인된 Codex의 사용량을 쓴다. 경기 기록, 이전 코칭과 Codex가 요청한 영상 구간의 화면을 전송한다. 채팅과 알림이 포함될 수 있다. 경기별로 전송을 선택하려면 [수동 모드](IMAC.md)를 쓴다. 개인 목표와 이전 대화에서 옮긴 요약은 이 Mac의 Git 제외 파일 `imac/coaching-history.json`에만 보관한다. 연습은 집계에서 제외한다. 순서대로 등록하면 매 5번째 판에 직전 4경기와의 변화도 분석한다.

## 별도 서버를 직접 설정할 때

연구실 네트워크에서 허용된 경우에만 외부 HTTPS 주소를 연결한다. 아래 두 방법 모두 인터넷에서 인증 화면에 접근할 수 있고 중계망으로 영상이 이동한다. Mac에 접속할 수 없는 동안에는 PC 녹화 후 위 폴더로 직접 가져올 수 있다.

- 도메인이 없고 계속 같은 주소를 쓰려면 [Tailscale Funnel](https://tailscale.com/docs/features/tailscale-funnel)을 검토한다. 지원되는 Mac용 Tailscale 설치와 로그인, Funnel 허용이 필요하다. 대역폭 제한이 있어 실제 한 판의 전송 시간을 확인한다.
- 짧은 연결 테스트에는 [Cloudflare Quick Tunnel](https://developers.cloudflare.com/pages/how-to/preview-with-cloudflare-tunnel/)을 쓸 수 있다. 주소가 바뀌면 PC 주소 설정과 폰 알림 등록을 다시 한다.

HTTPS 주소의 루트를 `http://127.0.0.1:8173`으로 연결한다. Authorization, Range, Origin과 원래 Host를 유지하고 GET, HEAD, PUT, POST, DELETE와 최대 16 MiB 본문을 허용한다. 공용 인터넷으로 평문 HTTP를 열지 않는다. 외부 연결을 끊으려면 터널도 별도로 종료한다.

1. 일회용 코드 기능을 사용하지 않는 신뢰한 개인 PC에서는 Windows x64와 Intel Quick Sync 환경에서 일반 배포 ZIP을 풀고 **LiveCoach-Auto.cmd**를 실행한다. 설치 없이 같은 폴더의 LiveCoach13.exe를 사용한다. HTTPS 주소와 `upload` 키만 입력한다. 공용 PC에 열람 암호나 Codex 계정을 입력하지 않는다. 키를 가진 사람은 새 분석을 요청할 수 있다. 신뢰할 수 없는 PC에서는 로컬 녹화를 쓴다.
2. 롤을 실행하고 플레이한다. 게임 창과 Live Client API가 확인되면 녹화를 시작한다. 경기 프로세스 종료 후 원본과 JSON을 전송한다. 직접 전송한 경기는 Inbox 복사가 필요 없다. T 테스트와 Drive 모드는 제외한다.
3. 폰에서 같은 HTTPS 주소를 열고 `coach`와 `view` 암호로 로그인한다. iPhone은 [홈 화면에 추가](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/)한 뒤 그 아이콘으로 연다. **완료 알림 켜기**를 누르고 알림을 허용한다. 마지막으로 등록한 폰 한 대에만 보낸다. 알림에는 경기 ID와 처리 상태만 담긴다. 알림 없이도 페이지는 자동으로 갱신된다.
4. **Mac 수신 완료**까지 PC 프로그램을 유지한다. 전송 중에도 다음 경기를 감지한다. PC를 떠나기 전 Ctrl+C로 종료하고 공용 PC에 남는 영상과 기록을 확인한다. 키가 노출되면 Mac 프로그램을 종료하고 `.access.json`을 보관 폴더 밖으로 옮긴 후 재시작해 두 키를 교체한다.

## 전송과 복구

- 녹화 파일은 약 10분마다 나눈다. 네트워크 전송은 4 MiB씩 진행하며 일시 오류에 같은 위치에서 최대 5회 시도한다. 한 경기의 전송 제한은 30분이다. 수신한 파일의 크기를 모두 확인하고 완료 요청을 받은 후 분석을 한 번만 예약한다. 강제 종료 후 자동 이어 보내기는 지원하지 않는다. 실패하면 PC의 `%USERPROFILE%\Videos\LiveCoach` 아래 원본 폴더를 가져온다.
- 4 MiB는 전송 단위다. Mac에서 원본을 보관하고 Codex가 요청한 시점의 화면을 읽는다. 요청 사이의 동작은 놓칠 수 있다. 영상 편집 재시도 시 저장된 분석을 재사용한다.
- 저장소에서 Git이 무시하는 `games/`에는 최근 10경기의 원본과 그 이전 경기의 통계 및 코칭 자료가 남는다. Inbox와 PC의 원본은 별도로 남아 용량을 차지한다. 전송 중단 시 생긴 `.partial` 폴더도 확인한다.
- 저장소의 `recorder`에서 `LIVECOACH_ROOT="$PWD/../games" go run ./cmd/phone`으로 같은 폴더를 지정하면 수신과 복기만 한다. 자동 분석은 Python 실행기와 함께 제공된다.
