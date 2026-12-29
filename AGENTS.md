# soprin: assistente de reunião em tempo real (Superwhisper + agentes de IA)

Antes de dizer que terminou: `mise run check` (formatação, vet, golangci-lint, política de comentários, build para Windows/macOS, testes Go com -race, qmllint, testes da interface).
O hook de pre-commit roda o mesmo; ligue com `mise run setup`. O CI também, via `bin/ci` num container Arch; para reproduzir, numa cópia do repositório sem `build/`: `docker run --rm -v "$PWD:/src" -w /src archlinux bin/ci`.

Um binário só, `build/soprin` (`mise run build`): sem argumentos abre a janela; com argumentos é a CLI (`soprin start|stop|status|tail|replay|daemon|ask|answer|agents`).
Sem argumentos, rodado por um agente (`AI_AGENT`/`CLAUDECODE`), o `soprin` se recusa a abrir a janela de verdade, que não fecharia; abrir para o usuário de propósito: `SOPRIN_ALLOW_WINDOW=1 uwsm-app -- soprin`. Para ver a interface: `omarchy agent look app -- ./build/soprin` (com `SOPRIN_DEMO=recording` ou `SOPRIN_DEMO=idle` usa dados de demonstração, sem microfone).
Detecção de perguntas: `assist.Candidate` só filtra (largo, barato) e o agente decide com o contexto (`SEM PERGUNTA` vira `assist.dismissed`). Para melhorar, ponha o caso em `internal/core/assist/eval/perguntas.jsonl` e meça com `./build/soprin avaliar -agent claude`.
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
Os testes `TestContratoJSON` travam o formato; o que só passa pelo socket está em `events.Type.SocketOnly` (o store recusa).
Cada reunião guarda na pasta, além da transcrição: `contexto.md` (o que o usuário disse antes) e `notas.md` (o resumo do Wispr Flow no motor flow; senão, escritas pelo agente ao parar, com um modelo de `assist.BuiltinTemplates` ou de `~/.config/soprin/modelos/*.md`). A reunião seguinte com o mesmo tema (título sem números) recebe essas notas no prompt.
Vozes: `internal/core/voice` agrupa as falas de Outros (Pessoa 1, 2…) ao vivo; o modelo (`internal/adapters/wespeaker`) roda no `libonnxruntime.so` do Superwhisper e é baixado com `soprin vozes baixar`. Para mexer nos limiares, meça numa reunião gravada com `./build/soprin vozes testar PASTA`.
`soprin mcp` expõe as reuniões a outros agentes (`claude mcp add soprin -- soprin mcp`); o protocolo fica em `internal/core/mcp`, as ferramentas em `cmd/soprin/mcp.go`.

## Wispr Flow (motor padrão quando instalado; `soprin start -motor superwhisper` volta ao antigo)

- Sem API pública: `internal/adapters/wisprflow` reabre o Flow com `--remote-debugging-pipe` (canal privado do processo pai) e escuta o IPC `meetingRecorder:transcriptionEvent`, o mesmo que a aba Transcript desenha. Começa e para o Notetaker com `meetingRecorder:openWithMeeting`/`requestMeetingStop`, com o título da reunião do Soprin.
- Nada do Flow aparece na tela: ele abre com `--opened-at-login` (sem a janela principal) e, no Hyprland, `internal/adapters/hyprland` manda o Notetaker do Flow aberto pelo Soprin para o workspace `special:soprin-flow`, sem pegar foco (a regra só vale enquanto esse Flow está aberto). A barrinha de ditado do Flow continua visível.
- O Flow fecha quando o host do Soprin sai (o canal fecha). Os canais são internos (vistos na 1.6.1959): se uma atualização quebrar, `TestFormatoDoEventoDoFlow` mostra o formato esperado.
- Palavra por palavra vira `utterance.partial` (só no socket); a frase pronta vira `utterance`. Sem medidor de nível nesse motor.
- O que o Flow já faz, o Soprin pega dele em vez de refazer: ao parar, espera o resumo e a transcrição revisada (no `flow.sqlite` e em `meetings/<id>/refined.ndjson`, lidos pelo `sqlite3`) e grava `notas.md` e `transcricao-flow.jsonl`; a janela mostra a revisada no histórico. Reunião curta demais o Flow não resume: aí o agente escreve as notas. Para trazer depois: `soprin flow importar [PASTA]`.
- Visual: o Flow é a referência (títulos em EB Garamond, `ui.display`, fonte embutida em `src/fonts`; transcrição como documento, falas seguidas agrupadas pela seção `group` da ListView); as cores continuam vindo do tema do Omarchy.

## Superwhisper (comportamento observado, não documentado)

- `superwhisper transcribe` só enfileira e devolve `session_id`; o texto sai em `superwhisper read`, que mostra só o ditado mais recente e pode devolver `null`. Por isso o adapter é serializado.
- Um ditado do usuário durante a reunião pode sobrescrever o resultado: vira `chunk.error` (`ErrOverwritten`).
