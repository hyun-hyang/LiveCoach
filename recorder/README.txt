LiveCoach 자동 녹화 (Windows x64 · Intel Quick Sync)
개인 iMac 자동 코칭
Mac에서 LiveCoach-Auto.command를 실행하고 외부 HTTPS 주소를 연결한 경우에 사용합니다.
압축을 풀고 LiveCoach-Auto.cmd를 실행해 HTTPS 주소와 업로드 전용 키를 입력하세요.
열람 암호는 공용 PC에 입력하지 마세요. 키가 노출되면 Mac에서 교체하세요.
롤을 실행하면 자동 대기합니다. 경기 종료 후 원본 영상과 기록을 iMac에 보내며 화면 알림과 채팅이 포함될 수 있습니다.
Mac은 경기 기록과 표본 화면을 Codex에 보냅니다. 구독 사용량이 차감될 수 있습니다.
클라이언트를 종료해도 계속 대기합니다. Mac 수신 완료를 확인한 뒤 Ctrl+C로 종료하세요.
중단 시 자동 복구되지 않습니다. PC에 남은 원본을 확인하세요.

로컬 녹화용 바로가기 설치
압축을 풀고 LiveCoach를 종료한 뒤 Install.cmd를 한 번 실행하세요.
이전 연동판을 이미 설치한 경우에만 Restore.cmd로 롤 게임 모드 바로가기를 먼저 복원하세요.
설치 위치는 %LOCALAPPDATA%\LiveCoach\Recorder입니다.
설치 시 기존 롤 게임 모드 바로가기와 Windows 시작 프로그램은 변경하지 않습니다.

바탕화면의 ‘LiveCoach 자동 녹화’를 열면 최소화된 상태에서 경기를 기다립니다.
롤은 평소처럼 별도로 실행하세요. 해상도 변경이 필요한 PC에서는 롤 게임 모드로 실행해도 됩니다.
처음 10분 동안 롤 클라이언트가 감지되지 않거나 감지 후 약 12초간 종료 상태이면 대기를 끝냅니다.
녹화 중에는 경기가 끝날 때까지 유지합니다. 다음 경기는 새 폴더에 저장합니다.
엔진 검사나 녹화 재시도가 최종 실패하면 종료합니다. 직접 실행해 P로 검사하세요.
실행 인수 --auto는 롤을 실행하지 않고 자동 대기만 합니다.

QSV 검사 후 %USERPROFILE%\Videos\LiveCoach에 실행별 detection-*.log를 남깁니다.
게임 창 감지와 첫 인코딩 프레임 확인 여부를 기록합니다. 경기 종료 후 validation.log도 확인하세요.

직접 실행 시
LiveCoach 1.3 베타 · Windows x64 · Intel Quick Sync
LiveCoach13.exe 하나를 실행하세요. 리플레이 설정은 필요 없습니다.
P는 합성 영상으로 하드웨어 인코더를 검사합니다. T와 A도 시작 전에 이 검사를 수행합니다.
T는 앞에 있는 롤 게임 창을 약 60초 녹화합니다. 연습 모드에서 테스트하세요. 종료 후 review.html이 생성되며 미션 이력에서 제외됩니다.
A는 한 경기용입니다. 실행 뒤 롤을 플레이하세요. 이미 열린 경기에도 연결합니다.
A와 D는 종료 후 경기 폴더의 review.html에서 전체 경기를 복기할 수 있습니다.
이전 미션은 %USERPROFILE%\Videos\LiveCoach\previous_feedback.md에 UTF-8로 저장해 두세요.
D는 정상 종료 시 같은 원본 파일 안에서 본인 사망 전 약 20초와 이후 5초를 추가로 저장합니다.
analysis_request.txt와 경기 JSON, 미션, 원본 영상은 내용을 검토하고 필요한 파일만 직접 공유하세요.
게임 시각과 영상 위치는 추정값입니다. API 수집 실패 시에도 녹화를 계속하며 일부 기록이 누락될 수 있습니다.
Q는 메뉴에서 종료합니다. 대기 또는 녹화 중에는 Ctrl+C를 한 번 누르고 종료 안내를 기다리세요.
리플레이와 로비는 대상이 아닙니다. 롤의 로컬 Live Client API와 게임 창이 모두 확인되면 시작합니다.
다른 창으로 전환하면 녹화를 중단하고 복귀 시 새 파일을 시작합니다. 게임 창이 닫히면 종료합니다.
일시 전환이나 해상도 변경 시 화면 일부가 누락될 수 있습니다. 같은 게임에서 창이 재생성되면 최대 12초 동안 기다립니다.
DXGI로 기본 GPU의 회전하지 않은 모니터에서 게임 영역을 캡처합니다. 전체 화면과 테두리 없음은 같은 방식입니다. 창 모드에서는 한 모니터 안에 게임을 놓으세요. 알림이나 전환 화면이 포함될 수 있으니 공유 전에 확인하세요.
2초 이상 거의 검은 화면이 감지되면 녹화 구간 종료 후 경고합니다. 감지 결과는 log에서 black_duration을 찾으세요. 캡처 오류 시 최대 두 번 재시도합니다.
환경에 따라 검은 화면, 정지 화면, 커서 누락이 생길 수 있습니다. 최초 영상은 반드시 재생해 보세요.
출력은 %USERPROFILE%\Videos\LiveCoach 아래 경기별 폴더입니다. 기본값은 로컬 저장입니다. 개인 서버가 설정된 경우 T를 제외한 일반 녹화에서 원본과 경기 기록을 전송합니다.
--drive는 QR 승인 후 운영자 Google Drive에 통계와 원본만 전송합니다. 이 모드의 경기 폴더는 승인별 Drive- 하위에 생성됩니다.
종료 시 match_data.json에 마지막 관측값과 누락 구간 수를, timeline.json에 시각별 CS·KDA와 이벤트를 기록합니다.
창을 전환해도 수집은 계속됩니다. video가 null이면 영상이 없거나 위치를 알 수 없습니다. 영상 위치는 추정값입니다.
960×540 20fps 무음 H.264 QSV, 목표 1.2Mbps, 약 10분마다 분할합니다. 파일 크기는 가변입니다.
CPU 인코딩으로 전환하지 않습니다. 캡처와 크기 변환에 CPU가 쓰입니다.
T와 A 종료 후 validation.log에서 녹화 시도, 재연결, 예상 분할 파일 누락과 검은 화면 경고를 확인하세요. 경고가 없어도 직접 재생해 보세요.
game_001.log 등에서 영상 길이, 프레임 수, 가능한 경우 FFmpeg의 평균 CPU 비율을 확인하세요.
CPU는 전체 논리 프로세서 기준 추정치입니다. 실제 게임 FPS는 롤 Ctrl+F로 녹화 전후 같은 장면에서 비교하세요.
Windows 실기 및 HD 530 동작은 미검증입니다. QSV 초기화 실패 시 오류 내용을 확인하세요.
Go 1.24.4 빌드
GOOS=windows GOARCH=amd64 go build -buildvcs=false -trimpath -ldflags="-s -w" -o LiveCoach13.exe .
Riot CA https://static.developer.riotgames.com/docs/lol/riotgames.pem (프로그램 내부에서만 사용)
FFmpeg 7.1, copyright FFmpeg developers, GPLv3 (LICENSE.txt)
https://ffmpeg.org/releases/ffmpeg-7.1.tar.xz
Unmodified Windows executable from imageio-ffmpeg 0.6.0 win_amd64 wheel
https://pypi.org/project/imageio-ffmpeg/0.6.0/#files
Wheel SHA256 02fa47c83703c37df6bfe4896aab339013f62bf02c5ebf2dce6da56af04ffc0a
To rebuild, extract ffmpeg-win-x86_64-v7.1.exe from the wheel, zip as ffmpeg.exe
at root of engine.zip in this folder.
