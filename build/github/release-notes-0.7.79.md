QuotaDock 0.7.79 — 백그라운드 터미널 창과 일시적인 사용량 표시 끊김을 수정했습니다.

**QuotaDock** is a Windows desktop widget for Claude, OpenAI Codex,
Google Antigravity (Gemini), and Grok usage limits and reset timers.
This release includes the local installation and diagnostics improvements from 0.7.78.

## Fixed

- Antigravity 사용량 조회 중 CLI 자동 업데이트가 Windows Terminal 창을 잠깐 열던 문제를
  수정했습니다. QuotaDock이 실행하는 조회 프로세스에서만 자동 업데이트를 비활성화합니다.
- 일시적인 연결 실패나 빈 사용량 응답에는 마지막 정상 측정 시각부터 최대 5분간 기존 값을
  유지합니다. 새로고침을 반복해도 유예 시간이 줄거나 늘지 않으며, 로그인 만료는 즉시 표시합니다.
- 공급자 연결 실패 시 `error.unavailable` 대신 번역된 안내를 표시합니다. 12개 언어에 적용했습니다.
- 로컬 설치 시 설치기와 실행 파일의 체크섬 및 설치된 버전을 확인하고, 실행 중이던 앱을 다시 시작합니다.

## Changed

- 일반 릴리스의 반복적인 정상 갱신·배치 로그를 줄이고 로그 크기를 제한했습니다.
  로컬에서 전체 진단을 명시적으로 활성화한 경우에는 기존 진단 기록을 유지합니다.

## Files

| File | Purpose |
|---|---|
| `QuotaDock-0.7.79-win-x64-portable.exe` | Portable executable |
| `QuotaDock-0.7.79-win-x64-Setup.exe` | Installer |
| `SHA256SUMS.txt` | Checksums |

The Windows Package Manager catalog receives new versions after review:
`winget install jungdosa.QuotaDock`.

Windows 10 22H2+ / 11, x64. Binaries are unsigned; verify downloads against
`SHA256SUMS.txt`.
