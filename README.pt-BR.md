# claude-sysbar

[English](README.md) | [简体中文](README.zh-CN.md) | [日本語](README.ja.md) | [한국어](README.ko.md) | [Deutsch](README.de.md) | Português | [Español](README.es.md)

[![CI](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml/badge.svg)](https://github.com/shougao/claude-sysbar/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/shougao/claude-sysbar)](https://github.com/shougao/claude-sysbar/releases) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Linha de status (statusline) para o Claude Code: CPU, memória, disco e o que resta dos limites de 5 horas e 7 dias, no macOS, Linux e Windows.

![Linha de status do Claude Code mostrando o uso de CPU, memória e disco e os limites restantes do Claude](docs/assets/status-line.svg)

## Recursos

- Atualiza a cada 5 segundos.
- Mostra quanto resta do limite de 5 horas, do limite de 7 dias e do contexto: `5h`, `7d` e `ctx`. As outras porcentagens indicam o uso.
- Ocupa sempre uma única linha: o que não cabe na largura do terminal é omitido.
- Colore cada porcentagem de verde, amarelo ou vermelho. O uso fica amarelo a partir de 70% e vermelho a partir de 90%; o restante fica amarelo com 30% ou menos e vermelho com 10% ou menos.
- Um único programa pequeno, sem dependências para instalar e sem processo em segundo plano.
- Roda localmente: não acessa a rede nem consome tokens.
- Nunca substitui uma linha de status existente sem você pedir.

## Instalação

Há versões prontas para macOS, Linux (testado no Ubuntu) e Windows, em x64 e arm64.

**macOS e Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.sh | bash
```

**Windows (PowerShell)**

```powershell
irm https://raw.githubusercontent.com/shougao/claude-sysbar/main/install.ps1 | iex
```

O script verifica o checksum SHA-256 do download, instala o programa em `~/.claude/bin` e o adiciona às configurações do Claude Code. Para atualizar, execute-o novamente.

**Homebrew (macOS e Linux)**

```bash
brew install shougao/tap/claude-sysbar
claude-sysbar install
```

O segundo comando adiciona o programa às configurações do Claude Code. Para atualizar, execute `brew upgrade claude-sysbar`. Se você instalou com o Homebrew, use `claude-sysbar` no lugar de `~/.claude/bin/claude-sysbar` nos comandos desta página.

Você também pode baixar um arquivo compactado em [Releases](https://github.com/shougao/claude-sysbar/releases).

## Uso

A linha de status aparece na parte inferior do Claude Code. Para ver a parte do sistema no terminal (no Windows, o programa se chama `claude-sysbar.exe`):

```console
$ ~/.claude/bin/claude-sysbar
cpu 16% · mem 27/48g 57% · disk 289/460g 63%
```

Se você já tiver outra linha de status, o instalador não mexe nela. Para substituí-la, execute:

```bash
~/.claude/bin/claude-sysbar install --force
```

Para conferir a versão instalada:

```bash
~/.claude/bin/claude-sysbar --version
```

## Configuração

| Opção | Padrão | Significado |
|---|---|---|
| `statusLine.refreshInterval` em `settings.json` | `5` | Segundos entre as atualizações |
| Variável de ambiente `NO_COLOR` | não definida | Defina como `1` para desativar as cores |
| Variável de ambiente `CLAUDE_CONFIG_DIR` | `~/.claude` | Pasta que contém o `settings.json` |

## O que é alterado

- Adiciona `statusLine` ao `~/.claude/settings.json`, depois de salvar um backup na mesma pasta.
- Guarda a última leitura de CPU em uma pasta `claude-sysbar` no diretório de cache do usuário.

## Desinstalação

**macOS e Linux**

```bash
~/.claude/bin/claude-sysbar uninstall
rm ~/.claude/bin/claude-sysbar
```

**Windows (PowerShell)**

```powershell
~/.claude/bin/claude-sysbar.exe uninstall
Remove-Item ~/.claude/bin/claude-sysbar.exe
```

**Homebrew (macOS e Linux)**

```bash
claude-sysbar uninstall
brew uninstall claude-sysbar
```

## Alternativas

O claude-sysbar mostra o uso do sistema e os limites restantes do Claude em uma única linha, sem nada para configurar. Outra ferramenta pode atender você melhor:

- [ccstatusline](https://github.com/sirmalloc/ccstatusline): temas, layouts personalizados e informações de modelo e git.
- [Claude HUD](https://github.com/jarrodwatts/claude-hud): um plugin que também mostra ferramentas em execução, agentes e o progresso das tarefas.
- [understatus](https://github.com/ictechgy/understatus): uso do sistema com temas, bateria e rede, somente no macOS.

## Solução de problemas

- **A CPU mostra `--`:** o uso é a diferença entre duas leituras, então a primeira atualização ainda não tem valor. Ele aparece na seguinte.
- **`5h` ou `7d` não aparece:** o Claude Code só fornece esses dados nos planos Pro, Max e Ultra, depois da primeira resposta da sessão. Um limite que seu plano não tem não é mostrado. Em um terminal estreito, o que não cabe também é omitido.
- **Os limites parecem desatualizados:** os dados vêm da sessão atual, então o uso em outras janelas pode não aparecer até a próxima resposta.
- **A linha de status está vazia:** o Claude Code só a exibe em pastas nas quais você confia. Configurações gerenciadas pela sua organização também podem desativá-la.
- **Ela some por um momento:** o Claude Code a oculta durante pedidos de permissão e no menu de ajuda.
- **O sistema mostra um aviso de segurança:** o programa não tem assinatura de código. No macOS, use o comando de instalação em vez de baixar pelo navegador. Cada versão inclui um `checksums.txt`.
- **A memória difere do Monitor de Atividade no macOS:** esta ferramenta conta tudo, exceto a memória livre e a inativa.
- **WSL:** os números são da máquina virtual do WSL, não do Windows.

## Como contribuir

Issues e pull requests são bem-vindos. Você precisa da versão do Go indicada em `go.mod`.

```bash
git clone https://github.com/shougao/claude-sysbar.git
cd claude-sysbar
go test ./...
CGO_ENABLED=0 go build -o claude-sysbar .
```

## Apoie o projeto

Se o claude-sysbar for útil para você, você pode me pagar um café.

[![Ko-fi](https://img.shields.io/badge/Ko--fi-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/yamada219)

## Licença

[MIT](LICENSE)
