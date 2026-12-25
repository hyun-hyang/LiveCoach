# LiveCoach

리그 오브 레전드 한 경기를 내 시점으로 녹화하고, 경기 후 다음 판에서 연습할 한 가지를 찾는 프로젝트입니다.

**v1.2 베타**는 Windows x64와 Intel Quick Sync 환경에서 사용하는 로컬 녹화 도구입니다. 본인 CS와 KDA, 경기 이벤트를 영상과 함께 저장합니다. AI 코칭은 [개발 계획](docs/ROADMAP.md)에 있습니다.

## 빌드

Windows x64에서 Go 1.24.4 이상과 Python 3.9 이상을 설치하고 PowerShell에서 실행합니다.

```powershell
cd recorder
python prepare_engine.py
go test ./...
go build -buildvcs=false -trimpath -ldflags="-s -w" -o LiveCoach12.exe .
.\LiveCoach12.exe
```

준비 스크립트는 PyPI에서 imageio-ffmpeg 0.6.0 Windows 휠을 내려받고 휠과 FFmpeg의 SHA-256을 검증해 로컬 빌드에 필요한 engine.zip을 만듭니다. 합성 영상 테스트에는 PATH에 ffmpeg와 ffprobe가 필요합니다.

## 첫 녹화

1. **P**로 하드웨어 인코더를 검사합니다. CPU 인코딩으로 자동 전환하지 않습니다.
2. 연습 모드에서 **T**로 60초간 녹화하고 직접 재생해 검은 화면이나 멈춤이 없는지 확인합니다.
3. **A**로 한 경기를 녹화합니다. 중간에 끝내려면 Ctrl+C를 한 번 누르고 종료 안내를 기다립니다.

A와 T 모두 종료 시 경기 폴더에 `match_data.json`(마지막 관측값과 누락 구간 수), `timeline.json`(시각별 CS·KDA, 이벤트, 영상 위치와 수집 누락 구간)을 저장합니다. 녹화 중 다른 창으로 전환해도 데이터 수집은 계속됩니다. `video: null`은 연결할 영상이 없거나 위치를 확인할 수 없다는 뜻입니다. 강제 종료하면 JSON이 저장되지 않을 수 있습니다.

기본 출력은 `%USERPROFILE%\Videos\LiveCoach` 아래의 무음 MP4입니다. 960×540, 20fps로 약 10분마다 파일을 나눕니다. 다른 창으로 전환하면 녹화가 중단되고 복귀하면 새 파일을 시작합니다. 화면 알림이나 채팅이 포함될 수 있으므로 공유 전 확인하세요. 자동 업로드 기능은 없습니다.

T와 A 종료 후 경기 폴더의 `validation.log`에서 구간별 녹화 결과와 경고를 확인하세요. [Windows 베타 검증 절차](docs/BETA_VALIDATION.md)에 따라 분할 경계와 창 전환 전후를 직접 재생해 보세요.

[녹화 제약과 조작법](recorder/README.txt) · [제품 요구사항](docs/PRD.md) · [구조](docs/ARCHITECTURE.md)

## 외부 구성 요소

- [Riot Live Client Data API](https://developer.riotgames.com/docs/lol#game-client-api_live-client-data-api)와 [Riot 공개 인증서](https://static.developer.riotgames.com/docs/lol/riotgames.pem)를 사용합니다.
- [FFmpeg 7.1](https://ffmpeg.org/)은 로컬 빌드 시 실행 파일에 포함됩니다. [GPLv3 전문](recorder/LICENSE.txt)은 FFmpeg 관련 고지입니다. 빌드 결과물을 재배포하려면 해당 바이너리에 대응하는 전체 소스 및 빌드 자료 제공 등 라이선스 의무를 확인하세요. 이 저장소에는 바이너리가 없습니다.

LiveCoach isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.
