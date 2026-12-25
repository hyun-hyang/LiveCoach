# LiveCoach 개발 안내

- 현재 Go 모듈은 recorder/에 있다. 변경 전에 docs/PRD.md와 docs/ROADMAP.md에서 구현 범위를 확인한다.
- recorder/에서 go test ./...를 실행한다. Windows 빌드 전 python prepare_engine.py로 엔진을 준비한다. 교차 빌드 성공과 Windows 실기 검증을 구분해 보고한다.
- 테스트에는 합성 데이터와 로컬 모의 서버를 사용한다. 영상, 로그, 개인 식별 정보, 인증 정보, 실행 파일과 엔진 압축 파일을 커밋하지 않는다.
- 전체 경기 복기와 경기당 한 가지 미션을 중심으로 설계한다. 수집이 실패해도 녹화를 유지하고 누락을 명시한다.
