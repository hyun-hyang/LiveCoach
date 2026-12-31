# 경기 종료 후 iMac 자동 코칭

LiveCoach가 경기 폴더를 완성하면 Mac에서 Codex CLI를 한 번 실행한다. 결과를 `analysis.json`으로 받아 웹 피드백과 한글 자막 영상에 함께 쓴다. 기존 채팅에 메시지를 보내거나 대화를 읽어 오는 과정은 없다.

## 도메인 없이 이 Mac에서 시작하기

1. [준비 절차](IMAC.md#소스에서-준비)를 확인한다. 기존 LiveCoach가 실행 중이면 해당 터미널에서 Ctrl+C로 종료하고 [LiveCoach-Auto.command](../imac/LiveCoach-Auto.command)를 연다. 실행 중에는 터미널 창을 유지한다. 외부 연결은 자동으로 열리지 않는다.
2. Mac에서 [복기 페이지](http://127.0.0.1:8173/)를 연다. 계정은 `coach`다. 터미널에서 `open -e ~/LiveCoach-Mobile/.access.json`을 실행하면 열람 암호 `view`와 PC용 전송 키 `upload`를 확인할 수 있다. 이 파일을 공유하지 않는다.
3. Finder에서 ⇧⌘G를 누르고 `~/LiveCoach-Mobile/Inbox`로 이동한다. **LiveCoach로 녹화한 경기 폴더 전체**를 넣는다. 예시는 아래와 같다.

```text
Inbox/
  20261231-190000-123/
    match_data.json
    timeline.json
    game_001_000.mp4
    game_001_001.mp4
```

4. 파일 크기와 수정 시간이 15초간 그대로이고 목록과 영상 길이가 기록과 일치하면 분석을 시작한다. 과거 MP4만 있다면 위 형식으로 새 경기 폴더를 만들고 파일명을 맞춘 후 복사를 마친 **마지막에** 빈 파일 `READY`를 그 안에 넣는다. 기록이 없으면 10~20분 사망 횟수 등은 판정할 수 없다. 같은 경기 ID는 다시 등록하지 않는다.
5. 페이지에서 지난 숙제, 경기 평가, 결정적 실수와 다른 선택, 다음 숙제 하나를 확인한다. 텍스트가 먼저 나오고 편집이 끝나면 코칭 영상이 열린다. Mac 알림은 시스템의 알림 허용 설정에 따른다.

자동 모드에 넣는 경기마다 로그인된 Codex의 사용량을 쓴다. 경기 기록과 이전 코칭 요약 최대 4회, 화면 표본 최대 28장에 채팅과 알림이 포함될 수 있다. 경기별로 전송을 선택하려면 [수동 모드](IMAC.md)를 쓴다. 개인 목표와 이전 대화에서 옮긴 요약은 이 Mac의 Git 제외 파일 `imac/coaching-history.json`에만 보관한다. 연습은 집계에서 제외한다. 순서대로 등록하면 매 5번째 판에 직전 4경기와의 변화도 분석한다.

## PC방과 폰을 연결할 때

연구실 네트워크에서 허용된 경우에만 외부 HTTPS 주소를 연결한다. 아래 두 방법 모두 인터넷에서 인증 화면에 접근할 수 있고 중계망으로 영상이 이동한다. Mac에 접속할 수 없는 동안에는 PC 녹화 후 위 폴더로 직접 가져올 수 있다.

- 도메인이 없고 계속 같은 주소를 쓰려면 [Tailscale Funnel](https://tailscale.com/docs/features/tailscale-funnel)을 검토한다. 지원되는 Mac용 Tailscale 설치와 로그인, Funnel 허용이 필요하다. 대역폭 제한이 있어 실제 한 판의 전송 시간을 확인한다.
- 짧은 연결 테스트에는 [Cloudflare Quick Tunnel](https://developers.cloudflare.com/pages/how-to/preview-with-cloudflare-tunnel/)을 쓸 수 있다. 주소가 바뀌면 PC 주소 설정과 폰 알림 등록을 다시 한다.

HTTPS 주소의 루트를 `http://127.0.0.1:8173`으로 연결한다. Authorization, Range, Origin과 원래 Host를 유지하고 GET, HEAD, PUT, POST, DELETE와 최대 16 MiB 본문을 허용한다. 공용 인터넷으로 평문 HTTP를 열지 않는다. 외부 연결을 끊으려면 터널도 별도로 종료한다.

1. Windows x64와 Intel Quick Sync가 지원되는 PC에서 배포 ZIP을 풀고 **LiveCoach-Auto.cmd**를 실행한다. 설치 없이 같은 폴더의 LiveCoach13.exe를 사용한다. HTTPS 주소와 `upload` 키만 입력한다. 공용 PC에 열람 암호나 Codex 계정을 입력하지 않는다. 키를 가진 사람은 새 분석을 요청할 수 있다. 신뢰할 수 없는 PC에서는 로컬 녹화를 쓴다.
2. 롤을 실행하고 플레이한다. 게임 창과 Live Client API가 확인되면 녹화를 시작한다. 경기 프로세스 종료 후 원본과 JSON을 전송한다. 직접 전송한 경기는 Inbox 복사가 필요 없다. T 테스트와 Drive 모드는 제외한다.
3. 폰에서 같은 HTTPS 주소를 열고 `coach`와 `view` 암호로 로그인한다. iPhone은 [홈 화면에 추가](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/)한 뒤 그 아이콘으로 연다. **완료 알림 켜기**를 누르고 알림을 허용한다. 마지막으로 등록한 폰 한 대에만 보낸다. 알림에는 경기 ID와 처리 상태만 담긴다. 알림 없이도 페이지는 자동으로 갱신된다.
4. **Mac 수신 완료**까지 PC 프로그램을 유지한다. 전송 중에도 다음 경기를 감지한다. PC를 떠나기 전 Ctrl+C로 종료하고 공용 PC에 남는 영상과 기록을 확인한다. 키가 노출되면 Mac 프로그램을 종료하고 `.access.json`을 보관 폴더 밖으로 옮긴 후 재시작해 두 키를 교체한다.

## 전송과 복구

- 녹화 파일은 약 10분마다 나눈다. 네트워크 전송은 4 MiB씩 진행하며 일시 오류에 같은 위치에서 최대 5회 시도한다. 한 경기의 전송 제한은 30분이다. 수신한 파일의 크기를 모두 확인하고 완료 요청을 받은 후 분석을 한 번만 예약한다. 강제 종료 후 자동 이어 보내기는 지원하지 않는다. 실패하면 PC의 `%USERPROFILE%\Videos\LiveCoach` 아래 원본 폴더를 가져온다.
- 4 MiB는 전송 단위다. Mac에서 FFmpeg로 장면을 추출해 [Codex CLI의 이미지 입력](https://developers.openai.com/codex/cli/reference/)으로 전달한다. 전체 동작을 연속 분석하지 않으므로 표본 밖의 행동은 놓칠 수 있다. 영상 편집 재시도 시 저장된 분석을 재사용한다.
- Mac의 `~/LiveCoach-Mobile`에는 최근 10경기의 원본과 그 이전 경기의 통계 및 코칭 자료가 남는다. Inbox와 PC의 원본은 별도로 남아 용량을 차지한다. 전송 중단 시 생긴 `.partial` 폴더도 확인한다.
- 기존 `go run ./cmd/phone` 단독 실행은 수신과 복기만 한다. 자동 분석은 Python 실행기와 함께 제공된다.
