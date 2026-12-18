QuotaDock 0.7.93 — Grok 로그인, 요금제 표시, 계정별 이름.

**QuotaDock** is a Windows desktop widget for Claude, OpenAI Codex,
Google Antigravity (Gemini), and Grok usage limits and reset timers.

## Added

- Grok도 Claude와 같은 앱 안 로그인 창을 쓸 수 있고, 계정은 최대 5개입니다.
  비밀번호는 xAI로만 가고, 쿠키는 그 계정의 창 프로필에 남습니다.
- Antigravity와 Grok에 요금제 표시를 넣었습니다. Antigravity는 IDE가 실행 중일 때만
  IDE 계정 등급을 보여주고, 첫 Grok 계정은 공식 CLI 설정에서 읽습니다.
  등급을 알 수 없으면 표시하지 않으며, 다른 Grok 계정의 등급을 복사하지 않습니다.
- 같은 공급자에 계정이 둘 이상이면 설정에 입력한 이름이 공급자 이름 옆에 나옵니다.
  Claude, Codex, Antigravity, Grok 이름은 그대로입니다.
- 사용량을 불러오는 동안에는 이전 시각 대신 불러오는 중이라는 문구를 표시합니다.
- 새 설치의 기본 화면은 컴팩트 모드입니다. 이미 저장한 화면 모드는 유지합니다.

## Fixed

- Claude 계정에서 빼기를 누르면 그 계정은 더 이상 갱신하지 않습니다.
- 시간 초과가 그대로 돌아오면 마지막 사용량을 유지합니다. 유지 한도는 기존과 같이 5분입니다.
- Antigravity CLI가 로그인되지 않은 상태면 세션이 끝날 때까지 끊지 않고, 다음 주기에 다시 시도합니다.
- Antigravity 재설정 시각이 `MM/DD/YYYY HH:MM:SS` 형식이어도 UTC로 읽습니다.

## Files

| File | Purpose |
|---|---|
| `QuotaDock-0.7.93-win-x64-portable.exe` | Portable executable |
| `QuotaDock-0.7.93-win-x64-Setup.exe` | Installer |
| `SHA256SUMS.txt` | Checksums |

The Windows Package Manager catalog receives new versions after review:
`winget install jungdosa.QuotaDock`.

Windows 10 22H2+ / 11, x64. Binaries are unsigned; verify downloads against
`SHA256SUMS.txt`.
