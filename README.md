# Soprinho

**English** · [Português](README.pt-BR.md)

*Soprinho* is Brazilian Portuguese for "a little whisper", as in whispering someone the answer.

A meeting and interview assistant for Linux. It transcribes your voice and the computer's audio live, sentence by sentence, flags the questions people ask you, and suggests an answer with the AI agent you already use: Claude, Codex, GitHub Copilot or Grok.

![soprinho recording a meeting: questions get flagged and the assistant suggests an answer](docs/demo.gif)

A higher quality version of the video is in [docs/demo.mp4](docs/demo.mp4).

## What it does

- **Live transcript**: the microphone is "You" and the computer's audio (the call) is "Others". Transcription runs on [Superwhisper](https://superwhisper.com).
- **Flagged questions**: every question from "Others" is highlighted in the conversation and gets a card in the assistant panel.
- **Suggested answers**: a few short bullet points you can read in seconds. It answers every question on its own, or only when you press `A`. You can also ask anything about the meeting (`Ctrl+K`).
- **Interview mode**: the assistant speaks as you, the candidate, using only what is in your files (résumé, job description).
- **History**: every meeting is saved as text and audio in `~/Reunioes`.
- **One program**: `soprinho` with no arguments opens the window; with arguments it is the command line. It follows the Omarchy theme and language, or the light or dark theme you pick.

## Install

Needs Go, CMake, Qt 6 (base, declarative, svg), ffmpeg, PulseAudio or PipeWire, and Superwhisper.

```sh
mise run install   # builds and installs into ~/.local: binary, app launcher entry and icon
```

Then open **Soprinho** from the app launcher (`Super + Space`).

## AI agents

soprinho drives each agent's command line tool, with your own account and subscription. Under **Settings → Assistant** you can install, sign in to and sign out of each one; signing in opens a terminal, and soprinho reuses the CLI's own login.

| Agent | CLI | Sign in |
|---|---|---|
| Claude | `claude` | `soprinho agents login claude` |
| Codex | `codex` | `soprinho agents login codex` |
| GitHub Copilot | `copilot` | `soprinho agents login copilot` |
| Grok | `grok` | `soprinho agents login grok` |

`soprinho agents` shows the state of all of them. On Omarchy, `soprinho agents install NAME` installs the CLI.

## Shortcuts

| Key | Action |
|---|---|
| `Space` | Start or stop recording |
| `Ctrl+N` | Name the next meeting |
| `A` | Answer the latest question |
| `Ctrl+K` | Ask the assistant |
| `Ctrl+1` / `2` / `3` | Live, history, settings |
| `Ctrl+F` | Search |
| `Ctrl+T` | Switch between the Omarchy theme, light and dark |
| `?` / `F1` | Show the shortcuts |
| `Q` | Quit (asks first while recording) |

## Command line

```sh
soprinho start -title "Daily" -agent claude          # record in the foreground (Ctrl+C to stop)
soprinho start -mode entrevista -profile ~/cv.md     # interview mode, with your résumé as context
soprinho daemon                                      # wait in the background, no window
soprinho status | stop | tail                        # follow the meeting being recorded
soprinho answer [ID]                                 # answer the latest question (or question ID)
soprinho ask "what did we agree on?"                 # ask anything about the meeting
soprinho replay -agent nenhum recording.ogg          # run the whole pipeline over a recorded file
```

The mode names (`reuniao`, `entrevista`) and `-agent nenhum` (no assistant) are Portuguese on the command line.

The window, the command line and other programs all talk to the same recorder over a socket at `$XDG_RUNTIME_DIR/soprinho/soprinho.sock`. The event and command formats live in `internal/core/events` and `internal/core/api`.

## Development

```sh
mise run setup   # turns on the pre-commit hook
mise run check   # formatting, lint, comment policy, Go and UI tests
SOPRINHO_DEMO=recording omarchy agent look app -- ./build/soprinho   # see the window with demo data
bin/demo         # re-records the videos in docs/ from docs/demo.en.tour and docs/demo.pt-BR.tour
```

CI (`.github/workflows/check.yml`) runs `bin/ci` in a clean Arch container: it installs the dependencies and runs the same `mise run check`. The architecture and project rules are in [AGENTS.md](AGENTS.md).

## License

MIT
