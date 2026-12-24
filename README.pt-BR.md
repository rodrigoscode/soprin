# Soprinho

[English](README.md) · **Português**

O nome vem de "soprar a resposta": dizer baixinho a resposta para alguém.

Assistente de reunião e de entrevista para Linux. Transcreve ao vivo a sua voz e o áudio do computador, frase a frase, marca as perguntas que fazem para você e sugere a resposta com o agente de IA que você já usa: Claude, Codex, GitHub Copilot ou Grok.

![O soprinho gravando uma reunião: as perguntas aparecem marcadas e o assistente sugere a resposta](docs/demo.pt-BR.gif)

O vídeo em qualidade maior está em [docs/demo.pt-BR.mp4](docs/demo.pt-BR.mp4).

## O que ele faz

- **Transcrição ao vivo**: o microfone vira "Você" e o áudio do computador (a chamada) vira "Outros". A transcrição usa o [Superwhisper](https://superwhisper.com).
- **Perguntas marcadas**: toda pergunta de "Outros" ganha destaque na conversa e um cartão no painel do assistente.
- **Respostas sugeridas**: em poucos tópicos curtos, para ler em segundos. Ele responde sozinho a cada pergunta, ou só quando você aperta `A`. Também dá para perguntar qualquer coisa sobre a reunião (`Ctrl+K`).
- **Modo entrevista**: o assistente fala como você, o candidato, usando só o que está nos seus arquivos (currículo, vaga).
- **Histórico**: cada reunião fica salva como texto e áudio em `~/Reunioes`.
- **Um programa só**: `soprinho` sem argumentos abre a janela; com argumentos é a linha de comando. Segue o tema e o idioma do Omarchy, ou o tema claro ou escuro que você escolher.

## Instalar

Precisa de Go, CMake, Qt 6 (base, declarative, svg), ffmpeg, PulseAudio ou PipeWire e do Superwhisper.

```sh
mise run install   # compila e instala em ~/.local: binário, atalho no menu de apps e ícone
```

Depois é só abrir o **Soprinho** pelo menu de apps (`Super + Espaço`).

## Agentes de IA

O soprinho usa a ferramenta de linha de comando de cada agente, com a sua própria conta e assinatura. Em **Ajustes → Assistente** dá para instalar, entrar e sair de cada um; o login abre num terminal e o soprinho reaproveita o login da própria CLI.

| Agente | CLI | Entrar |
|---|---|---|
| Claude | `claude` | `soprinho agents login claude` |
| Codex | `codex` | `soprinho agents login codex` |
| GitHub Copilot | `copilot` | `soprinho agents login copilot` |
| Grok | `grok` | `soprinho agents login grok` |

`soprinho agents` mostra o estado de todos. No Omarchy, `soprinho agents install NOME` instala a CLI.

## Atalhos

| Tecla | Ação |
|---|---|
| `Espaço` | Começar ou parar a gravação |
| `Ctrl+N` | Dar nome à próxima reunião |
| `A` | Responder à última pergunta |
| `Ctrl+K` | Perguntar ao assistente |
| `Ctrl+1` / `2` / `3` | Ao vivo, histórico, ajustes |
| `Ctrl+F` | Buscar |
| `Ctrl+T` | Alternar entre o tema do Omarchy, claro e escuro |
| `?` / `F1` | Mostrar os atalhos |
| `Q` | Sair (pergunta antes se estiver gravando) |

## Linha de comando

```sh
soprinho start -title "Daily" -agent claude          # grava em primeiro plano (Ctrl+C para parar)
soprinho start -mode entrevista -profile ~/cv.md     # entrevista, com o seu currículo como contexto
soprinho daemon                                      # fica esperando, sem janela
soprinho status | stop | tail                        # acompanha a reunião que está gravando
soprinho answer [ID]                                 # responde à última pergunta (ou à de número ID)
soprinho ask "o que ficou combinado?"                # pergunta livre sobre a reunião
soprinho replay -agent nenhum gravacao.ogg           # roda o fluxo inteiro sobre um áudio gravado
```

A janela, a linha de comando e outros programas falam com o mesmo gravador por um socket em `$XDG_RUNTIME_DIR/soprinho/soprinho.sock`. O formato dos eventos e dos comandos está em `internal/core/events` e `internal/core/api`.

## Desenvolvimento

```sh
mise run setup   # liga o hook de pre-commit
mise run check   # formatação, lint, política de comentários, testes Go e da interface
SOPRINHO_DEMO=recording omarchy agent look app -- ./build/soprinho   # ver a janela com dados de demonstração
bin/demo         # regrava os vídeos de docs/ seguindo os roteiros docs/demo.en.tour e docs/demo.pt-BR.tour
```

O CI (`.github/workflows/check.yml`) roda `bin/ci` num container Arch limpo: instala as dependências e roda o mesmo `mise run check`. A arquitetura e as regras do projeto estão no [AGENTS.md](AGENTS.md).

## Licença

MIT
