# claude-sysbar

[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Deutsch](README.de.md) | [Português](README.pt-BR.md) | Español

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Línea de estado (statusline) para Claude Code: CPU, memoria, disco y lo que queda de los límites de 5 horas y 7 días, en macOS, Linux y Windows.

![Línea de estado de Claude Code con el uso de CPU, memoria y disco y los límites restantes de Claude](docs/assets/status-line.svg)

## Características

- Se actualiza cada 5 segundos.
- Muestra cuánto queda del límite de 5 horas, del límite de 7 días y del contexto: `5h`, `7d` y `ctx`. Los demás porcentajes indican el uso.
- Ocupa siempre una sola línea: lo que no cabe en el ancho de la terminal se omite.
- Colorea cada porcentaje de verde, amarillo o rojo. El uso pasa a amarillo desde el 70 % y a rojo desde el 90 %; lo restante pasa a amarillo con el 30 % o menos y a rojo con el 10 % o menos.
- Un único programa pequeño, sin dependencias que instalar ni procesos en segundo plano.
- Funciona en local: no accede a la red ni consume tokens.
- Nunca reemplaza una línea de estado existente sin que se lo pidas.

## Instalación

Hay versiones compiladas para macOS, Linux (probado en Ubuntu) y Windows, en x64 y arm64.

**macOS y Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

El script verifica la suma SHA-256 de la descarga, instala el programa en `~/.claude/bin` y lo añade a la configuración de Claude Code. Para actualizar, vuelve a ejecutarlo.

**Homebrew (macOS y Linux)**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

El segundo comando añade el programa a la configuración de Claude Code. Para actualizar, ejecuta `brew upgrade claude-sysbar`. Si lo instalaste con Homebrew, usa `claude-sysbar` en lugar de `~/.claude/bin/claude-sysbar` en los comandos de esta página.

También puedes descargar un archivo comprimido desde [Releases](https://github.com/shougao/claude-sysbar/releases).

## Uso

La línea de estado aparece en la parte inferior de Claude Code. Para ver la parte del sistema en una terminal (en Windows, el programa se llama `claude-sysbar.exe`):

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

Si ya tienes otra línea de estado, el instalador no la modifica. Para reemplazarla, ejecuta:

```bash
~/.claude/bin/claude-sysbar install --force
```

Para comprobar la versión instalada:

```bash
~/.claude/bin/claude-sysbar --version
```

## Configuración

| Opción | Valor predeterminado | Significado |
|---|---|---|
| `statusLine.refreshInterval` en `settings.json` | `5` | Segundos entre actualizaciones |
| Variable de entorno `NO_COLOR` | sin definir | Asígnale `1` para desactivar los colores |
| Variable de entorno `CLAUDE_CONFIG_DIR` | `~/.claude` | Carpeta que contiene `settings.json` |

## Qué modifica

- Añade `statusLine` a `~/.claude/settings.json`, después de guardar una copia de seguridad en la misma carpeta.
- Guarda la última lectura de CPU en una carpeta `claude-sysbar` dentro del directorio de caché del usuario.

## Desinstalación

**macOS y Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows (PowerShell)**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew (macOS y Linux)**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## Alternativas

claude-sysbar muestra el uso del sistema y los límites restantes de Claude en una sola línea, sin nada que configurar. Puede que otra herramienta te convenga más:

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): temas, diseños personalizados e información del modelo y de git.
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): un plugin que también muestra las herramientas en ejecución, los agentes y el progreso de las tareas.
- [understatus](https://github.com/ictechgy/understatus): uso del sistema con temas, batería y red, solo en macOS.

## Solución de problemas

- **La CPU muestra `--`:** el uso es la diferencia entre dos lecturas, así que la primera actualización aún no tiene valor. Aparece en la siguiente.
- **No aparece `5h` o `7d`:** Claude Code solo ofrece estos datos en los planes Pro, Max y Ultra, después de la primera respuesta de la sesión. Un límite que tu plan no tiene no se muestra. En una terminal estrecha también se omite lo que no cabe.
- **Los límites parecen desactualizados:** los datos provienen de la sesión actual, así que el uso en otras ventanas puede no reflejarse hasta la siguiente respuesta.
- **La línea de estado está vacía:** Claude Code solo la muestra en carpetas en las que confías. La configuración administrada por tu organización también puede desactivarla.
- **Desaparece por un momento:** Claude Code la oculta durante las solicitudes de permiso y en el menú de ayuda.
- **El sistema muestra una advertencia de seguridad:** el programa no tiene firma de código. En macOS, usa el comando de instalación en lugar de descargarlo con el navegador. Cada versión incluye un `checksums.txt`.
- **La memoria no coincide con el Monitor de Actividad de macOS:** esta herramienta cuenta todo salvo la memoria libre y la inactiva.
- **WSL:** los valores corresponden a la máquina virtual de WSL, no a Windows.

## Contribuir

Se agradecen los issues y pull requests. Necesitas la versión de Go indicada en `go.mod`.

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## Apoya el proyecto

Si claude-sysbar te resulta útil, puedes invitarme a un café.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## Licencia

[MIT](LICENSE)
