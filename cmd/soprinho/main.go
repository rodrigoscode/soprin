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

	"soprinho/internal/adapters/unixsock"
	"soprinho/internal/clock"
	"soprinho/internal/core/api"
	"soprinho/internal/core/assist"
	"soprinho/internal/core/events"
	"soprinho/internal/core/vad"
)

const usageText = `uso:
  soprinho                       abre o app (no binário com interface)
  soprinho start  [-title NOME] [-mode reuniao|entrevista] [-agent claude|codex|copilot|grok|nenhum]
             [-model M] [-auto=false] [-profile arq1,arq2] [-pause 500ms] [-max-chunk 10s]
             [-mic DEV] [-system DEV] [-no-system]
  soprinho replay [mesmas opções] [-realtime] ARQUIVO   roda o fluxo inteiro sobre uma gravação
  soprinho daemon                fica aberto sem janela, esperando start/stop
  soprinho stop | status | tail [-json]
  soprinho answer [ID]           responde a última pergunta detectada, ou a de número ID (ligue num atalho)
  soprinho ask TEXTO             pergunta livre sobre a reunião
  soprinho agents [status | login|logout|install [-wait] NOME]`

func main() { os.Exit(cli(os.Args[1:])) }

func cli(args []string) int {
	cmds := map[string]func([]string) error{
		"start": start, "replay": replay, "daemon": daemon, "stop": stop, "status": status, "tail": tail,
		"answer": answer, "ask": ask, "agents": agents,
	}
	if len(args) == 0 || cmds[args[0]] == nil {
		fmt.Fprintln(os.Stderr, usageText)
		return 2
	}
	if err := cmds[args[0]](args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "soprinho:", err)
		return 1
	}
	return 0
}

func runtimeDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "soprinho")
	}
	return filepath.Join(os.TempDir(), "soprinho")
}

func statusPath() string { return filepath.Join(runtimeDir(), "status.json") }
func sockPath() string   { return filepath.Join(runtimeDir(), "soprinho.sock") }

func baseDir() (string, error) {
	if d := os.Getenv("SOPRINHO_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Reunioes"), err
}

func startFlags(fs *flag.FlagSet) func() api.StartOptions {
	var o api.StartOptions
	var auto bool
	var profile string
	d := vad.DefaultConfig()
	pause, maxChunk := fs.Duration("pause", d.SilenceEnd, "pausa que fecha uma frase; menor = texto mais rápido, mais frases cortadas"),
		fs.Duration("max-chunk", d.MaxChunk, "fala contínua é cortada neste tempo; menor = aparece antes, risco de cortar palavra")
	fs.StringVar(&o.Title, "title", "", "nome da reunião")
	fs.StringVar(&o.Mode, "mode", string(assist.Meeting), "reuniao ou entrevista")
	fs.StringVar(&o.Agent, "agent", "claude", "agente de IA: "+strings.Join(agentNames, ", ")+" ou nenhum")
	fs.StringVar(&o.Model, "model", "", "modelo do agente (ex.: haiku, mais rápido)")
	fs.StringVar(&profile, "profile", "", "arquivos com seu contexto (currículo, vaga), separados por vírgula")
	fs.BoolVar(&auto, "auto", true, "responde sozinho a cada pergunta; false = só no soprinho answer")
	return func() api.StartOptions {
		o.Manual = !auto
		o.PauseMS, o.MaxChunkMS = int(pause.Milliseconds()), int(maxChunk.Milliseconds())
		if profile != "" {
			o.Profile = strings.Split(profile, ",")
		}
		return o
	}
}

func start(args []string) error {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	opts := startFlags(fs)
	mic := fs.String("mic", "", "fonte do microfone (padrão: o do sistema)")
	system := fs.String("system", "", "fonte do áudio do sistema (padrão: o que sai nas caixas)")
	noSystem := fs.Bool("no-system", false, "grava só o microfone")
	if err := fs.Parse(args); err != nil {
		return err
	}
	o := opts()
	o.Mic, o.System, o.NoSystem = *mic, *system, *noSystem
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
	o := opts()
	o.File, o.Realtime = fs.Arg(0), *realtime
	if o.Title == "" {
		o.Title = "Replay " + filepath.Base(o.File)
	}
	return record(o)
}

func record(o api.StartOptions) (err error) {
	r, err := call(api.Request{Cmd: api.CmdStart, Start: &o}, 30*time.Second)
	if err == nil {
		fmt.Fprintf(os.Stderr, "gravando no soprinho que já está aberto, em %s. soprinho stop para parar\n", r.Status.Dir)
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
	fmt.Fprintf(os.Stderr, "gravando em %s. Ctrl+C ou soprinho stop para parar\n", st.Dir)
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
	fmt.Fprintf(os.Stderr, "soprinho esperando em %s (Ctrl+C para sair)\n", sockPath())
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
	text := strings.TrimSpace(strings.Join(args, " "))
	if text == "" {
		return errors.New("uso: soprinho ask TEXTO")
	}
	r, err := call(api.Request{Cmd: api.CmdAsk, Text: text}, 2*time.Minute)
	if err != nil {
		return err
	}
	fmt.Println(r.Answer.Text)
	return nil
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
