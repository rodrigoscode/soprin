# soprin: assistente de reunião em tempo real (Superwhisper + agentes de IA)

Antes de dizer que terminou: `mise run check` (formatação, vet, golangci-lint, política de comentários, build para Windows/macOS, testes Go com -race, qmllint, testes da interface).
O hook de pre-commit roda o mesmo; ligue com `mise run setup`. O CI também, via `bin/ci` num container Arch; para reproduzir, numa cópia do repositório sem `build/`: `docker run --rm -v "$PWD:/src" -w /src archlinux bin/ci`.

Um binário só, `build/soprin` (`mise run build`): sem argumentos abre a janela; com argumentos é a CLI (`soprin start|stop|status|tail|replay|daemon|ask|answer|agents`).
Sem argumentos, rodado por um agente (`AI_AGENT`/`CLAUDECODE`), o `soprin` se recusa a abrir a janela de verdade, que não fecharia; abrir para o usuário de propósito: `SOPRIN_ALLOW_WINDOW=1 uwsm-app -- soprin`. Para ver a interface: `omarchy agent look app -- ./build/soprin` (com `SOPRIN_DEMO=recording` ou `SOPRIN_DEMO=idle` usa dados de demonstração, sem microfone).
Teste real: `SOPRIN_DIR=/tmp/soprin ./build/soprin daemon`, depois `./build/soprin replay -agent nenhum -realtime gravacao.ogg` (as falas entram como "Outros"), `./build/soprin status`, `./build/soprin stop`.

## Arquitetura hexagonal (o lint impõe: .golangci.yml)

| Pasta | Papel | Pode |
|---|---|---|
| internal/core/* | núcleo e portas (audio.Source, transcriber.Transcriber, agent.Agent/Account, meeting.Store, events.Sink, hub) | só portas; sem os, os/exec, net, syscall ou adapters |
| internal/adapters/<ferramenta> | superwhisper, pulse, ffmpeg, claude, codex, copilot, grok, agentcli (o que os agentes compartilham), omarchy (instalar CLIs), store (disco), unixsock (socket) | os, os/exec, net |
| internal/clock | único que lê o relógio | time.Now, time.Sleep |
| cmd/soprin | liga os adapters nas portas (host.go); CLI; bridge.go exporta o núcleo para C | fmt.Print, os.Exit, syscall, cgo |
| src/, tests/ | interface Qt Quick (C++/QML) que fala com o núcleo só pela porta `Core` (GoCore no app, DemoCore/FakeCore nos testes) | Qt |

Quem grava é sempre um host Go: o `soprin daemon`, o `soprin start` em primeiro plano ou a própria janela (se nenhum estiver escutando no socket). Os outros viram clientes do socket.
Agente novo: um adapter que implementa `agent.Provider` (Status devolve `agent.ErrNotInstalled` sem a CLI), registrado em cmd/soprin/agents.go (`agentNames`, `agentLabels`, `provider()`). A janela lista, instala e faz login sozinha a partir daí.
Código só de um sistema operacional: adapter com sufixo `_linux.go`/`_windows.go`.
`src/theme.*`, `src/translator.*`, `bin/build` e `bin/test` vêm do modelo de apps do Omarchy: não edite, atualize a partir do modelo.

## Contratos públicos

`internal/core/events` (`events.jsonl`, `status.json`) e `internal/core/api` (socket `$XDG_RUNTIME_DIR/soprin/soprin.sock`) são o que a GUI, o plugin da barra e assistentes leem.
Os testes `TestContratoJSON` travam o formato. `audio.level` só passa pelo socket (subscribe), nunca vai para o `events.jsonl`.

## Superwhisper (comportamento observado, não documentado)

- `superwhisper transcribe` só enfileira e devolve `session_id`; o texto sai em `superwhisper read`, que mostra só o ditado mais recente e pode devolver `null`. Por isso o adapter é serializado.
- Um ditado do usuário durante a reunião pode sobrescrever o resultado: vira `chunk.error` (`ErrOverwritten`).
