# claude-sysbar

[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | 한국어 | [Deutsch](README.de.md) | [Português](README.pt-BR.md) | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Claude Code 상태 표시줄(statusline) 도구입니다. CPU, 메모리, 디스크 사용량과 5시간 및 7일 한도의 남은 양을 표시합니다. macOS, Linux, Windows를 지원합니다.

![CPU, 메모리, 디스크 사용량과 Claude의 남은 한도를 표시하는 Claude Code 상태 표시줄](docs/assets/status-line.svg)

## 기능

- 5초마다 새로 고칩니다.
- 5시간 한도, 7일 한도, 컨텍스트의 남은 양을 `5h`, `7d`, `ctx`로 표시합니다. 나머지 백분율은 사용률입니다.
- 항상 한 줄로 표시하며, 터미널 너비에 맞지 않는 항목은 생략합니다.
- 백분율을 녹색, 노란색, 빨간색으로 표시합니다. 사용률은 70% 이상이면 노란색, 90% 이상이면 빨간색이고, 남은 양은 30% 이하이면 노란색, 10% 이하이면 빨간색입니다.
- 작은 프로그램 하나로 동작하며, 별도의 런타임이나 백그라운드 프로세스가 필요 없습니다.
- 로컬에서만 실행되며, 네트워크에 접속하거나 토큰을 사용하지 않습니다.
- 기존 상태 표시줄을 임의로 바꾸지 않습니다.

## 설치

macOS, Linux(Ubuntu에서 테스트), Windows용으로 빌드된 프로그램을 x64와 arm64로 제공합니다.

**macOS 및 Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows(PowerShell)**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

스크립트는 다운로드한 파일의 SHA-256 체크섬을 확인하고, 프로그램을 `~/.claude/bin`에 설치한 다음 Claude Code 설정에 추가합니다. 업그레이드하려면 다시 실행하면 됩니다.

**Homebrew(macOS 및 Linux)**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

두 번째 명령은 프로그램을 Claude Code 설정에 추가합니다. 업그레이드하려면 `brew upgrade claude-sysbar`를 실행합니다. Homebrew로 설치한 경우 이 문서의 `~/.claude/bin/claude-sysbar` 대신 `claude-sysbar`를 사용합니다.

[Releases](https://github.com/shougao/claude-sysbar/releases)에서 압축 파일을 직접 다운로드할 수도 있습니다.

## 사용법

상태 표시줄은 Claude Code 아래쪽에 나타납니다. 시스템 정보 부분은 터미널에서도 확인할 수 있습니다(Windows에서는 프로그램 이름이 `claude-sysbar.exe`입니다).

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

다른 상태 표시줄이 이미 있으면 설치 프로그램은 이를 변경하지 않습니다. 교체하려면 다음을 실행합니다.

```bash
~/.claude/bin/claude-sysbar install --force
```

설치된 버전을 확인합니다.

```bash
~/.claude/bin/claude-sysbar --version
```

## 설정

| 옵션 | 기본값 | 의미 |
|---|---|---|
| `settings.json`의 `statusLine.refreshInterval` | `5` | 새로 고침 간격(초) |
| 환경 변수 `NO_COLOR` | 설정 안 됨 | `1`로 설정하면 색을 끕니다 |
| 환경 변수 `CLAUDE_CONFIG_DIR` | `~/.claude` | `settings.json`이 있는 폴더 |

## 변경되는 내용

- `~/.claude/settings.json`에 `statusLine`을 추가합니다. 변경하기 전에 같은 위치에 백업을 저장합니다.
- 마지막 CPU 측정값을 사용자 캐시 디렉터리의 `claude-sysbar` 폴더에 저장합니다.

## 제거

**macOS 및 Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows(PowerShell)**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew(macOS 및 Linux)**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## 비슷한 도구

claude-sysbar는 시스템 사용량과 Claude의 남은 한도를 한 줄에 표시하며, 따로 설정할 필요가 없습니다. 용도에 따라 다음 도구가 더 적합할 수 있습니다.

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): 테마, 사용자 지정 레이아웃, 모델 및 git 정보가 필요한 경우.
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): 실행 중인 도구, 에이전트, 할 일 진행 상황도 표시하는 플러그인입니다.
- [understatus](https://github.com/ictechgy/understatus): 시스템 사용량과 함께 테마, 배터리, 네트워크 정보를 제공하며 macOS만 지원합니다.

## 문제 해결

- **CPU가 `--`로 표시됨:** 사용률은 두 측정값의 차이로 계산하므로 첫 번째 새로 고침에는 값이 없습니다. 다음 새로 고침부터 표시됩니다.
- **`5h` 또는 `7d`가 보이지 않음:** Claude Code는 Pro, Max, Ultra 요금제에서 세션의 첫 응답을 받은 뒤에만 이 정보를 제공합니다. 요금제에 없는 한도는 표시하지 않습니다. 터미널이 좁을 때도 맞지 않는 항목을 생략합니다.
- **한도가 최신이 아닌 것처럼 보임:** 현재 세션의 정보를 표시하므로, 다른 창에서 사용한 양은 다음 응답 전까지 반영되지 않을 수 있습니다.
- **상태 표시줄이 비어 있음:** Claude Code는 신뢰하는 폴더에서만 상태 표시줄을 표시합니다. 조직에서 관리하는 설정 때문에 비활성화되었을 수도 있습니다.
- **잠시 사라짐:** 권한 확인 창이나 도움말 메뉴가 열려 있는 동안에는 Claude Code가 상태 표시줄을 숨깁니다.
- **보안 경고가 표시됨:** 이 프로그램에는 코드 서명이 없습니다. macOS에서는 브라우저로 다운로드하지 말고 설치 명령을 사용하십시오. 모든 릴리스에는 `checksums.txt`가 포함됩니다.
- **macOS 활성 상태 보기와 메모리 값이 다름:** 이 도구는 여유 메모리와 비활성 메모리를 제외한 전체를 사용량으로 계산합니다.
- **WSL:** Windows가 아니라 WSL 가상 머신의 값이 표시됩니다.

## 기여하기

이슈와 풀 리퀘스트를 환영합니다. `go.mod`에 명시된 버전의 Go가 필요합니다.

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## 후원하기

claude-sysbar가 도움이 되었다면 커피 한 잔으로 후원하실 수 있습니다.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## 라이선스

[MIT](LICENSE)
