# claude-sysbar

[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | Deutsch | [Português](README.pt-BR.md) | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Statuszeile (statusline) für Claude Code: CPU, Speicher, Festplatte und verbleibende 5-Stunden- und 7-Tage-Limits, unter macOS, Linux und Windows.

![Statuszeile von Claude Code mit CPU-, Speicher- und Festplattenauslastung sowie verbleibenden Claude-Limits](docs/assets/status-line.svg)

## Funktionen

- Aktualisiert sich alle 5 Sekunden.
- Zeigt, wie viel vom 5-Stunden-Limit, vom 7-Tage-Limit und vom Kontext übrig ist: `5h`, `7d` und `ctx`. Die anderen Prozentwerte geben die Auslastung an.
- Bleibt einzeilig: Was nicht in die Breite des Terminals passt, wird weggelassen.
- Färbt jeden Prozentwert grün, gelb oder rot ein: Die Auslastung wird ab 70 % gelb und ab 90 % rot, der verbleibende Anteil ab 30 % gelb und ab 10 % rot.
- Ein einziges kleines Programm, ohne zusätzliche Laufzeitumgebung und ohne Hintergrundprozess.
- Läuft lokal: kein Netzwerkzugriff, kein Token-Verbrauch.
- Ersetzt eine vorhandene Statuszeile nur, wenn Sie es ausdrücklich verlangen.

## Installation

Fertige Programme gibt es für macOS, Linux (getestet unter Ubuntu) und Windows, jeweils für x64 und arm64.

**macOS und Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

Das Skript überprüft die SHA-256-Prüfsumme des Downloads, installiert das Programm in `~/.claude/bin` und trägt es in die Einstellungen von Claude Code ein. Führen Sie es zum Aktualisieren einfach erneut aus.

**Homebrew (macOS und Linux)**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

Der zweite Befehl trägt das Programm in die Einstellungen von Claude Code ein. Zum Aktualisieren führen Sie `brew upgrade claude-sysbar` aus. Verwenden Sie bei einer Installation mit Homebrew `claude-sysbar` anstelle von `~/.claude/bin/claude-sysbar` in den Befehlen auf dieser Seite.

Alternativ können Sie ein Archiv unter [Releases](https://github.com/shougao/claude-sysbar/releases) herunterladen.

## Verwendung

Die Statuszeile erscheint am unteren Rand von Claude Code. Die Systemwerte können Sie auch im Terminal anzeigen (unter Windows heißt das Programm `claude-sysbar.exe`):

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

Wenn Sie bereits eine andere Statuszeile verwenden, lässt das Installationsprogramm sie unverändert. So ersetzen Sie sie:

```bash
~/.claude/bin/claude-sysbar install --force
```

So zeigen Sie die installierte Version an:

```bash
~/.claude/bin/claude-sysbar --version
```

## Konfiguration

| Option | Standard | Bedeutung |
|---|---|---|
| `statusLine.refreshInterval` in `settings.json` | `5` | Sekunden zwischen den Aktualisierungen |
| Umgebungsvariable `NO_COLOR` | nicht gesetzt | `1` schaltet die Farben aus |
| Umgebungsvariable `CLAUDE_CONFIG_DIR` | `~/.claude` | Ordner, der `settings.json` enthält |

## Was geändert wird

- Fügt `statusLine` in `~/.claude/settings.json` ein und speichert vorher eine Sicherungskopie im selben Ordner.
- Speichert den letzten CPU-Messwert im Ordner `claude-sysbar` in Ihrem Benutzer-Cache-Verzeichnis.

## Deinstallation

**macOS und Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows (PowerShell)**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew (macOS und Linux)**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## Alternativen

claude-sysbar zeigt Systemauslastung und verbleibende Claude-Limits in einer Zeile, ganz ohne Konfiguration. Je nach Bedarf passt ein anderes Werkzeug besser:

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): Themes, eigene Layouts sowie Modell- und Git-Informationen.
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): ein Plugin, das auch laufende Tools, Agenten und den Fortschritt der Aufgaben anzeigt.
- [understatus](https://github.com/ictechgy/understatus): Systemauslastung mit Themes, Akku und Netzwerk, nur für macOS.

## Fehlerbehebung

- **CPU zeigt `--`:** Die Auslastung ergibt sich aus der Differenz zweier Messwerte. Bei der ersten Aktualisierung gibt es daher noch keinen Wert; er erscheint bei der nächsten.
- **`5h` oder `7d` fehlt:** Claude Code liefert diese Werte nur bei Pro-, Max- und Ultra-Abos und erst nach der ersten Antwort in einer Sitzung. Limits, die Ihr Abo nicht hat, werden nicht angezeigt. In einem schmalen Terminal entfällt außerdem, was nicht hineinpasst.
- **Die Limits wirken veraltet:** Die Werte stammen aus der aktuellen Sitzung. Der Verbrauch in anderen Fenstern erscheint daher unter Umständen erst nach der nächsten Antwort.
- **Die Statuszeile ist leer:** Claude Code zeigt sie nur in Ordnern an, denen Sie vertrauen. Auch von Ihrer Organisation verwaltete Einstellungen können sie deaktivieren.
- **Sie verschwindet kurzzeitig:** Claude Code blendet sie bei Berechtigungsabfragen und im Hilfemenü aus.
- **Ihr System zeigt eine Sicherheitswarnung:** Das Programm ist nicht signiert. Verwenden Sie unter macOS den Installationsbefehl statt eines Browser-Downloads. Jede Version enthält eine `checksums.txt`.
- **Der Speicherwert weicht unter macOS von der Aktivitätsanzeige ab:** Dieses Programm zählt alles außer freiem und inaktivem Speicher.
- **WSL:** Die Werte beziehen sich auf die virtuelle WSL-Maschine, nicht auf Windows.

## Mitwirken

Issues und Pull Requests sind willkommen. Sie benötigen die in `go.mod` angegebene Go-Version.

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## Unterstützen

Wenn claude-sysbar Ihnen nützlich ist, können Sie mir einen Kaffee spendieren.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## Lizenz

[MIT](LICENSE)
