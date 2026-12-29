package wisprflow

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"soprin/internal/clock"
	"soprin/internal/core/events"
	"soprin/internal/core/live"
)

const realEvent = `{"tokens":[{"text":" Est","isFinal":true,"speaker":{"id":1001,"source":"system","name":null},"speakerId":1001,"startMs":9000,"endMs":9060,"isEndpoint":false,"language":"pt","liveProvider":{"provider":"soniox","relay":"v2"}},{"text":"á.","isFinal":true,"speaker":{"id":1001,"source":"system","name":null},"speakerId":1001,"startMs":9120,"endMs":9180,"isEndpoint":true,"language":"pt","liveProvider":{"provider":"soniox","relay":"v2"}},{"text":" Ok","isFinal":false,"speaker":{"id":1002,"source":"system","name":null},"speakerId":1002,"startMs":9500,"endMs":9560,"isEndpoint":false,"language":"pt","liveProvider":{"provider":"soniox","relay":"v2"}}],"source":"system","timeline":{"wallClockMs":1798488960498,"segment":0,"streamZeroEpochMs":1798488950719,"timestampOffsetMs":0}}`

func TestFormatoDoEventoDoFlow(t *testing.T) {
	b, source, ok := parseTranscription(json.RawMessage(realEvent))
	if !ok || source != "system" || b.Speaker != events.Others || len(b.Tokens) != 3 {
		t.Fatalf("evento do Flow não foi lido: %+v %q %v", b, source, ok)
	}
	got := b.Tokens[1]
	want := live.Token{Text: "á.", Final: true, End: true, Voice: 1001, Start: 9120 * time.Millisecond, Stop: 9180 * time.Millisecond}
	if got != want {
		t.Fatalf("token %+v, quero %+v", got, want)
	}
	if b.Tokens[2].Final || b.Tokens[2].Voice != 1002 {
		t.Fatalf("token provisório errado: %+v", b.Tokens[2])
	}
}

func TestEcoDoMicrofoneFicaDeFora(t *testing.T) {
	b, _, ok := parseTranscription(json.RawMessage(`{"tokens":[{"text":"eco","isFinal":true,"speaker":{"id":1}}],"source":"mic","latched":true}`))
	if !ok || b.Speaker != events.Me || len(b.Tokens) != 0 {
		t.Fatalf("eco devia virar lote vazio: %+v", b)
	}
}

type fakeFlow struct {
	t  *testing.T
	in *bufio.Reader
	w  io.Writer

	mu    sync.Mutex
	evals []string
	// WHY: dies plays a Flow that exits right after answering, as when the old one still held the instance lock.
	dies   bool
	closer io.Closer
}

func (f *fakeFlow) emit(session, method string, params any) {
	p, _ := json.Marshal(params)
	b, _ := json.Marshal(message{Method: method, Params: p, SessionID: session})
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _ = f.w.Write(append(b, 0))
}

func (f *fakeFlow) reply(id int, result any) {
	r, _ := json.Marshal(result)
	b, _ := json.Marshal(message{ID: id, Result: r})
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _ = f.w.Write(append(b, 0))
}

func (f *fakeFlow) page(id, url string) {
	f.emit("", "Target.targetCreated", map[string]any{"targetInfo": map[string]any{"targetId": id, "type": "page", "url": url}})
}

func (f *fakeFlow) tap(session, ch string, payload string) {
	body, _ := json.Marshal(map[string]any{"ch": ch, "payload": json.RawMessage(payload)})
	f.emit(session, "Runtime.bindingCalled", map[string]any{"name": binding, "payload": string(body)})
}

func (f *fakeFlow) serve() {
	for {
		b, err := f.in.ReadBytes(0)
		if err != nil {
			return
		}
		var m message
		if err := json.Unmarshal(b[:len(b)-1], &m); err != nil {
			f.t.Error(err)
			return
		}
		switch m.Method {
		case "Target.setDiscoverTargets":
			f.reply(m.ID, map[string]any{})
			if f.dies {
				_ = f.closer.Close()
				return
			}
			f.page("hub", "file:///x/renderer/hub/index.html")
			f.page("warm", "file:///x/renderer/meeting_recorder/index.html")
		case "Target.attachToTarget":
			var p struct {
				TargetID string `json:"targetId"`
			}
			_ = json.Unmarshal(m.Params, &p)
			f.reply(m.ID, map[string]any{"sessionId": "S-" + p.TargetID})
			f.emit("", "Target.attachedToTarget", map[string]any{"sessionId": "S-" + p.TargetID, "targetInfo": map[string]any{"targetId": p.TargetID}})
		case "Runtime.evaluate":
			var p struct {
				Expression string `json:"expression"`
			}
			_ = json.Unmarshal(m.Params, &p)
			f.mu.Lock()
			f.evals = append(f.evals, m.SessionID+" "+p.Expression)
			f.mu.Unlock()
			f.reply(m.ID, map[string]any{"result": map[string]any{"type": "string", "value": "ok"}})
			switch {
			case strings.Contains(p.Expression, chOpen):
				f.page("rec", "file:///x/renderer/meeting_recorder/index.html")
				go func() {
					_ = clock.Real{}.Sleep(context.Background(), 50*time.Millisecond)
					f.tap("S-hub", chTranscription, realEvent)
					f.tap("S-rec", chTranscription, realEvent)
					f.tap("S-rec", chTranscription, `{"tokens":[{"text":"Sim","isFinal":false,"speaker":{"id":1}}],"source":"mic"}`)
				}()
			case strings.Contains(p.Expression, chStop):
				go func() {
					f.tap("S-rec", chTranscription, `{"tokens":[{"text":"Sim.","isFinal":true,"isEndpoint":true,"speaker":{"id":1}}],"source":"mic"}`)
					f.tap("S-rec", chStreamEnd, `{"source":"mic"}`)
				}()
			}
		default:
			f.reply(m.ID, map[string]any{})
		}
	}
}

func TestComecaGravaEParaPeloFlow(t *testing.T) {
	var ff *fakeFlow
	launches := 0
	start := func(dies bool) (io.ReadCloser, io.WriteCloser) {
		toSoprinR, toSoprinW := io.Pipe()
		toFlowR, toFlowW := io.Pipe()
		ff = &fakeFlow{t: t, in: bufio.NewReader(toFlowR), w: toSoprinW, dies: dies, closer: toSoprinW}
		go ff.serve()
		return toSoprinR, toFlowW
	}
	quits, oldAlive := 0, 3
	hidden, released := make(chan int, 4), make(chan int, 4)
	f := &Flow{
		clk: clock.Real{},
		launch: func(context.Context) (io.ReadCloser, io.WriteCloser, int, func() error, error) {
			if oldAlive > 0 {
				t.Error("abriu o Flow novo com o antigo ainda fechando: o novo sai na hora")
			}
			launches++
			r, w := start(launches == 1)
			return r, w, 1000 + launches, func() error { return nil }, nil
		},
		quit: func(context.Context) { quits++ },
		Hide: func(ctx context.Context, pid int) error {
			hidden <- pid
			<-ctx.Done()
			released <- pid
			return nil
		},
		holder: func() int {
			if oldAlive >= 0 {
				return 4242
			}
			return 0
		},
		alive: func(pid int) bool {
			if pid != 4242 {
				t.Errorf("esperou o pid %d, quero o da trava", pid)
			}
			oldAlive--
			return oldAlive >= 0
		},
		Settle: 5 * time.Second,
		Open:   5 * time.Second,
		Quiet:  200 * time.Millisecond,
	}
	ctx, stop := context.WithCancel(context.Background())
	out := make(chan live.Batch, 64)
	done := make(chan error, 1)
	go func() { done <- f.Run(ctx, `Daily "time"`, out) }()

	var got []string
	collect := func(b live.Batch) {
		for _, tk := range b.Tokens {
			got = append(got, fmt.Sprintf("%s:%s:%v", b.Speaker, tk.Text, tk.Final))
		}
	}
	for len(got) < 4 {
		select {
		case b := <-out:
			collect(b)
		case err := <-done:
			t.Fatalf("Run saiu antes da hora: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatalf("só chegou %q", got)
		}
	}
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("parar demorou: com um lado encerrado, um silêncio curto devia bastar")
	}
	close(out)
	for b := range out {
		collect(b)
	}
	want := "outros: Est:true|outros:á.:true|outros: Ok:false|voce:Sim:false|voce:Sim.:true"
	if g := strings.Join(got, "|"); g != want {
		t.Fatalf("lotes\n tem   %s\n quero %s", g, want)
	}
	ff.mu.Lock()
	evals := strings.Join(ff.evals, "\n")
	ff.mu.Unlock()
	if !strings.Contains(evals, `S-hub window.electron.ipc.send("meetingRecorder:openWithMeeting", {title: "Daily \"time\"", source: "hub"})`) {
		t.Fatalf("não pediu para começar com o título na janela principal:\n%s", evals)
	}
	if !strings.Contains(evals, `S-rec window.electron.ipc.send("meetingRecorder:requestMeetingStop"`) {
		t.Fatalf("não pediu para parar na janela que gravou:\n%s", evals)
	}
	if quits != 1 {
		t.Fatalf("fechou o Flow antigo %d vezes, quero 1", quits)
	}
	if launches != 2 {
		t.Fatalf("abriu o Flow %d vezes, quero 2: o primeiro saiu ao abrir e devia ser aberto de novo", launches)
	}
	if a, b := <-hidden, <-hidden; a+b != 1001+1002 {
		t.Fatalf("escondeu as janelas dos pids %d e %d, quero as dos dois Flows abertos (1001 e 1002)", a, b)
	}
	select {
	case pid := <-released:
		if pid != 1001 {
			t.Fatalf("parou de esconder o Flow %d, que continua aberto", pid)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("o Flow que saiu ao abrir continua sendo vigiado no Hyprland")
	}
}
