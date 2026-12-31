# 구조

## v1.1

- recorder/live_windows.go가 로컬 게임 상태와 전경 창을 확인하고 녹화 프로세스를 관리한다.
- dxgi_windows.go가 캡처 영역을 계산한다. capture.go는 API 응답 검사, FFmpeg 인수 생성, 진행 상태 해석을 담당한다.
- engine_windows.go는 빌드에 포함된 FFmpeg를 임시 폴더에 풀고 사용 후 정리한다.

## v1.2 경기 데이터 수집

최초 경기 감지는 기존 gamestats를 사용한다. 이후 같은 게임 프로세스에서는 창 복귀 시 API 응답을 기다리지 않는다. match.go가 별도 고루틴에서 약 1초마다 로컬 allgamedata를 조회한다. 참가자 식별자는 본인 선택과 이벤트 역할 확인에만 쓰고 저장하지 않는다. 경기 내 EventID로 중복을 제거한다.

정상 종료와 Ctrl+C 처리 시 경기 폴더에 다음 파일을 쓴다. 시각 단위는 초다.

- match_data.json의 lastObserved는 마지막으로 확인한 게임 시각과 본인 CS, 킬, 데스, 어시스트다. 관측값이 없으면 null이다. sampleCount, eventCount, gapCount는 각각 관측 수, 이벤트 수, 수집 누락 구간 수다.
- timeline.json의 samples는 게임 시각별 관측값이다. events는 게임 시각순이며 본인 참여를 확인하면 playerRole에 killer, victim 또는 assist를 기록한다. video.file과 video.seconds는 재생할 파일과 파일 내 위치다. 녹화 공백이거나 시간 연결이 불확실하면 video는 null이다.
- collectionGaps는 요청 실패나 불완전한 응답이 이어진 구간을 앞뒤 게임 시각과 실패 횟수로 표시한다. 모르는 경계는 null이다. 누락된 CS나 KDA를 0으로 채우지 않는다.
- segments의 videoStart와 videoEnd는 해당 FFmpeg 실행 내에서 분할 목록에 보고된 실제 파일 경계다. gameStart와 gameEnd는 대응하는 게임 시각 추정값이다.

video.go는 첫 진행 보고 시각과 20fps 프레임 수로 캡처 시작을 추정하고 창 전환 시각에서 연결을 끊는다. API 요청과 응답의 중간 시각을 기준으로 게임 시각을 보간한다. 관측 간격이 3초를 넘거나 게임 시간이 증가하지 않거나 두 경과 시간의 차이가 0.75초를 넘으면 해당 간격은 연결하지 않는다. 첫 관측 전과 마지막 관측 후에는 최대 2초까지 게임 시계가 정상 속도로 흐른다고 가정한다. 파일 시작은 포함하고 끝은 제외한다. 인코더 지연이나 게임 일시 정지로 실제 위치와 오차가 생길 수 있다.

## v1.3 전체 경기 복기

v1.2 수집기가 관측한 게임 시각을 원본 영상 위치와 연결한다. match_data.json에 600초 이상 601초 미만의 첫 관측값과 영상 위치를 csAt10Minutes, videoAt10Minutes로 기록한다. 영상 공백이면 수치는 유지하고 위치만 null로 둔다.

review.html은 상대 경로로 원본을 재생하고 약 30초 간격의 관측과 전체 이벤트를 표시한다. 이전 미션은 경기 폴더의 상위 경로에서 읽고 다음 미션은 브라우저로 내려받는다. D 모드에서만 영상 위치가 확인된 본인 사망 이벤트를 FFmpeg 스트림 복사로 추출한다.

## 데스크톱과 콘솔 통합

두 실행 경로가 live_windows.go의 run과 match.go의 1초 수집기를 공유한다. FFmpeg 표준 출력의 CSV로 구간을 계산한다. 수집 종료 후 한 번만 미션을 계산해 경기 요약과 HTML에서 공유한다. 10분 직전과 직후의 누적 수치로 자동 미션을 판정한다. 10분대 첫 관측값인 csAt10Minutes와 자동 평가의 근거 시각은 다를 수 있다.

기존 previous_feedback.md는 자유 형식 메모로 유지한다. 로컬 Ollama 분석은 --coach로 명시적으로 요청할 때만 실행하며 영상과 메모는 보내지 않는다.
