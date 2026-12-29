package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"soprin/internal/adapters/unixsock"
	"soprin/internal/clock"
	"soprin/internal/core/api"
	"soprin/internal/core/assist"
	"soprin/internal/core/events"
	"soprin/internal/core/vad"
)

const usageText = `uso:
  soprin                       abre o app (no binário com interface)
  soprin start  [-title NOME] [-mode reuniao|entrevista] [-agent claude|codex|copilot|grok|nenhum]
             [-model M] [-auto=false] [-profile arq1,arq2] [-context TEXTO | -context-file ARQ] [-pause 500ms] [-max-chunk 10s]
             [-template MODELO] [-no-notes] [-no-voices] [-mic DEV] [-system DEV] [-no-system]
  soprin replay [mesmas opções] [-realtime] ARQUIVO   roda o fluxo inteiro sobre uma gravação
  soprin daemon                fica aberto sem janela, esperando start/stop
  soprin stop | status | tail [-json]
  soprin answer [ID]           responde a última pergunta detectada, ou a de número ID (ligue num atalho)
  soprin ask [-historico] TEXTO   pergunta livre sobre a reunião, ou com -historico sobre todas as já gravadas
  soprin notas [-template MODELO] [-agent A] [PASTA]   (re)escreve as notas da reunião (padrão: a última)
  soprin modelos               lista os modelos de notas (os seus ficam em ~/.config/soprin/modelos/*.md)
  soprin mini                  mostra ou esconde a janela compacta (ligue num atalho)
  soprin mcp                   servidor MCP (stdio) com suas reuniões, para Claude Code e outros agentes
  soprin vozes [baixar | esquecer | testar PASTA]   separa as vozes de Outros em Pessoa 1, Pessoa 2… (modelo local)
  soprin flow importar [PASTA]  traz o resumo e a transcrição revisada do Wispr Flow (padrão: a última reunião)
  soprin nomear [-dir PASTA] p1 [NOME]   dá nome a uma pessoa (e lembra a voz dela nas próximas reuniões)
  soprin agents [status | models [NOME] | login|logout|install [-wait] NOME]
  soprin avaliar [-agent A] [-model M] [-mode reuniao|entrevista]   mede o acerto na detecção de perguntas`

func main() { os.Exit(cli(os.Args[1:])) }

func cli(args []string) int {
	cmds := map[string]func([]string) error{
		"start": start, "replay": replay, "daemon": daemon, "stop": stop, "status": status, "tail": tail,
		"answer": answer, "ask": ask, "agents": agents, "avaliar": avaliar,
		"notas": notas, "modelos": modelos, "mini": mini, "mcp": mcpServe,
		"vozes": vozes, "nomear": nomear, "flow": flowCmd,
	}
	if len(args) == 0 || cmds[args[0]] == nil {
		fmt.Fprintln(os.Stderr, usageText)
		return 2
	}
	if err := cmds[args[0]](args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "soprin:", err)
		return 1
	}
	return 0
}

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "soprin")
	}
	return filepath.Join(os.TempDir(), "soprin")
}

func statusPath() string { return filepath.Join(runtimeDir(), "status.json") }
func sockPath() string   { return filepath.Join(runtimeDir(), "soprin.sock") }

func baseDir() (string, error) {
	if d := os.Getenv("SOPRIN_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Reunioes"), err
}

func startFlags(fs *flag.FlagSet) func() (api.StartOptions, error) {
	var o api.StartOptions
	var auto bool
	var profile, contextFile string
	d := vad.DefaultConfig()
	pause, maxChunk := fs.Duration("pause", d.SilenceEnd, "pausa que fecha uma frase; menor = texto mais rápido, mais frases cortadas"),
		fs.Duration("max-chunk", d.MaxChunk, "fala contínua é cortada neste tempo; menor = aparece antes, risco de cortar palavra")
	fs.StringVar(&o.Title, "title", "", "nome da reunião")
	fs.StringVar(&o.Mode, "mode", string(assist.Meeting), "reuniao ou entrevista")
	fs.StringVar(&o.Agent, "agent", "claude", "agente de IA: "+strings.Join(agentNames, ", ")+" ou nenhum")
	fs.StringVar(&o.Model, "model", "", "modelo do agente; vazio = o recomendado para tempo real (veja soprin agents models)")
	fs.StringVar(&profile, "profile", "", "arquivos com seu contexto (currículo, vaga), separados por vírgula")
	fs.StringVar(&o.Context, "context", "", "contexto desta reunião para o agente: pauta, participantes, anotações")
	fs.StringVar(&contextFile, "context-file", "", "arquivo com o contexto desta reunião (somado ao -context)")
	fs.StringVar(&o.Template, "template", "", "modelo das notas escritas ao parar (soprin modelos); vazio = o do modo")
	fs.BoolVar(&o.NoNotes, "no-notes", false, "não escreve as notas ao parar")
	fs.BoolVar(&o.NoVoices, "no-voices", false, "não separa as vozes de Outros em Pessoa 1, Pessoa 2…")
	fs.BoolVar(&auto, "auto", true, "responde sozinho a cada pergunta; false = só no soprin answer")
	return func() (api.StartOptions, error) {
		o.Manual = !auto
		o.PauseMS, o.MaxChunkMS = int(pause.Milliseconds()), int(maxChunk.Milliseconds())
		if profile != "" {
			o.Profile = strings.Split(profile, ",")
		}
		if contextFile != "" {
			data, err := os.ReadFile(contextFile)
			if err != nil {
				return o, fmt.Errorf("contexto: %w", err)
			}
			o.Context = strings.TrimSpace(o.Context + "\n\n" + string(data))
		}
		return o, nil
	}
}

func start(args []string) error {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	opts := startFlags(fs)
	mic := fs.String("mic", "", "fonte do microfone (padrão: o do sistema)")
	system := fs.String("system", "", "fonte do áudio do sistema (padrão: o que sai nas caixas)")
	noSystem := fs.Bool("no-system", false, "grava só o microfone")
	engine := fs.String("motor", "", "quem transcreve: flow (Wispr Flow, palavra por palavra) ou superwhisper; vazio = flow se estiver instalado")
	if err := fs.Parse(args); err != nil {
		return err
	}
	o, err := opts()
	if err != nil {
		return err
	}
	o.Mic, o.System, o.NoSystem, o.Engine = *mic, *system, *noSystem, *engine
	return record(o)
}

func replay(args []string) error {
	fs := flag.NewFlagSet("replay", flag.ExitOnError)
	opts := startFlags(fs)
	realtime := fs.Bool("realtime", false, "toca no ritmo real em vez do mais rápido possível")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("replay precisa de um arquivo de áudio")
	}
	o, err := opts()
	if err != nil {
		return err
	}
	o.File, o.Realtime = fs.Arg(0), *realtime
	if o.Title == "" {
		o.Title = "Replay " + filepath.Base(o.File)
	}
	return record(o)
}

func record(o api.StartOptions) (err error) {
	r, err := call(api.Request{Cmd: api.CmdStart, Start: &o}, 30*time.Second)
	if err == nil {
		fmt.Fprintf(os.Stderr, "gravando no soprin que já está aberto, em %s. soprin stop para parar\n", r.Status.Dir)
		return nil
	}
	if !errors.Is(err, unixsock.ErrNotRunning) {
		return err
	}

	h, serve, err := listen()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, serve.stop()) }()
	rec, err := h.begin(o)
	if err != nil {
		return err
	}
	st := rec.sess.Status()
	fmt.Fprintf(os.Stderr, "gravando em %s. Ctrl+C ou soprin stop para parar\n", st.Dir)
	sigCtx, stopSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSig()
	go func() {
		<-sigCtx.Done()
		h.Stop()
	}()
	runErr := <-rec.done
	fmt.Println(filepath.Join(st.Dir, "transcript.md"))
	return runErr
}

func daemon([]string) (err error) {
	h, serve, err := listen()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, serve.stop()) }()
	fmt.Fprintf(os.Stderr, "soprin esperando em %s (Ctrl+C para sair)\n", sockPath())
	sigCtx, stopSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSig()
	<-sigCtx.Done()
	if rec := h.current(); rec != nil {
		h.Stop()
		return <-rec.done
	}
	return nil
}

type server struct {
	cancel context.CancelFunc
	done   chan error
}

func (s server) stop() error {
	s.cancel()
	return <-s.done
}

func listen() (*host, server, error) {
	base, err := baseDir()
	if err != nil {
		return nil, server{}, err
	}
	if err := os.MkdirAll(runtimeDir(), 0o700); err != nil {
		return nil, server{}, err
	}
	ln, err := unixsock.Listen(sockPath())
	if err != nil {
		return nil, server{}, err
	}
	h := newHost(base)
	ctx, cancel := context.WithCancel(context.Background())
	s := server{cancel: cancel, done: make(chan error, 1)}
	go func() {
		s.done <- unixsock.Serve(ctx, ln, func(ctx context.Context, r api.Request) api.Response {
			return api.Handle(ctx, h, r)
		}, h.subscribe)
	}()
	return h, s, nil
}

func call(req api.Request, timeout time.Duration) (api.Response, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return unixsock.Call(ctx, sockPath(), req)
}

func stop([]string) error {
	_, err := call(api.Request{Cmd: api.CmdStop}, 5*time.Second)
	return err
}

func status([]string) error {
	r, err := call(api.Request{Cmd: api.CmdStatus}, 5*time.Second)
	var st events.Status
	switch {
	case err == nil:
		st = *r.Status
	case errors.Is(err, unixsock.ErrNotRunning):
		st = events.Status{V: events.SchemaVersion}
		if b, err := os.ReadFile(statusPath()); err == nil {
			_ = json.Unmarshal(b, &st)
		}
		st.Recording = false
	default:
		return err
	}
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}

func answer(args []string) error {
	req := api.Request{Cmd: api.CmdAnswer}
	if len(args) == 1 {
		id, err := strconv.Atoi(args[0])
		if err != nil || id <= 0 {
			return fmt.Errorf("%q não é o número de uma pergunta", args[0])
		}
		req.QuestionID = id
	}
	r, err := call(req, 5*time.Second)
	if err != nil {
		return err
	}
	fmt.Println("respondendo:", r.Question.Text)
	return nil
}

func ask(args []string) error {
	fs := flag.NewFlagSet("ask", flag.ExitOnError)
	history := fs.Bool("historico", false, "responde com todas as reuniões gravadas, não só a atual")
	name := fs.String("agent", "", "agente de IA (com -historico); vazio = o da reunião gravando, ou claude")
	model := fs.String("model", "", "modelo do agente")
	if err := fs.Parse(args); err != nil {
		return err
	}
	text := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if text == "" {
		return errors.New("uso: soprin ask [-historico] TEXTO")
	}
	req := api.Request{Cmd: api.CmdAsk, Text: text}
	if *history {
		req.Scope, req.Agent, req.Model = api.ScopeHistory, *name, *model
	}
	r, err := call(req, 3*time.Minute)
	if *history && errors.Is(err, unixsock.ErrNotRunning) {
		base, berr := baseDir()
		if berr != nil {
			return berr
		}
		a, aerr := newHost(base).AskHistory(context.Background(), *name, *model, text)
		if aerr != nil {
			return aerr
		}
		fmt.Println(a.Text)
		return nil
	}
	if err != nil {
		return err
	}
	fmt.Println(r.Answer.Text)
	return nil
}

func notas(args []string) error {
	fs := flag.NewFlagSet("notas", flag.ExitOnError)
	template := fs.String("template", "", "modelo das notas (soprin modelos); vazio = o do modo da reunião")
	name := fs.String("agent", "", "agente de IA; vazio = claude")
	model := fs.String("model", "", "modelo do agente")
	if err := fs.Parse(args); err != nil {
		return err
	}
	base, err := baseDir()
	if err != nil {
		return err
	}
	dir := fs.Arg(0)
	if dir == "" {
		ms, err := newHost(base).Meetings()
		if err != nil {
			return err
		}
		if len(ms) == 0 {
			return errors.New("nenhuma reunião gravada ainda")
		}
		dir = ms[0].Dir
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	req := api.Request{Cmd: api.CmdNotes, Dir: dir, Template: *template, Agent: *name, Model: *model}
	r, err := call(req, notesTimeout+10*time.Second)
	text := r.Notes
	if errors.Is(err, unixsock.ErrNotRunning) {
		fmt.Fprintln(os.Stderr, "escrevendo as notas…")
		text, err = newHost(base).Notes(context.Background(), dir, *template, *name, *model)
	}
	if err != nil {
		return err
	}
	fmt.Println(text)
	fmt.Fprintln(os.Stderr, "salvo em", filepath.Join(dir, notesFile))
	return nil
}

func modelos([]string) error {
	for _, t := range loadTemplates() {
		fmt.Printf("%-12s %s\n", t.Name, t.Label)
	}
	fmt.Fprintln(os.Stderr, "os seus: arquivos .md em", templatesDir())
	return nil
}

func mini([]string) error {
	_, err := call(api.Request{Cmd: api.CmdMini}, 5*time.Second)
	return err
}

func tail(args []string) error {
	fs := flag.NewFlagSet("tail", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "eventos crus")
	if err := fs.Parse(args); err != nil {
		return err
	}
	b, err := os.ReadFile(statusPath())
	if err != nil {
		return errors.New("nenhuma reunião")
	}
	var st events.Status
	if err := json.Unmarshal(b, &st); err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(st.Dir, "events.jsonl"))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	clk := clock.Real{}
	r := bufio.NewReader(f)
	p := &tailPrinter{w: os.Stdout, color: isTerminal(os.Stdout)}
	var partial string
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			partial += line
			p.Idle()
			if clk.Sleep(ctx, 100*time.Millisecond) != nil {
				p.flush()
				return p.err
			}
			continue
		}
		if err != nil {
			return err
		}
		line, partial = partial+line, ""
		var e events.Event
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		if *asJSON {
			fmt.Print(line)
		} else {
			p.Event(e)
		}
		if e.Type == events.TypeMeetingStop {
			p.flush()
			return p.err
		}
	}
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
