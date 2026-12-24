package server

import (
	"crave/internal/cards"
	"crave/internal/game"
	"crave/internal/store"
	"crave/internal/ui"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func newRoomCode() string {
	b := make([]byte, 6)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			b[i] = '2'
			continue
		}
		b[i] = codeAlphabet[n.Int64()]
	}
	return string(b)
}

type App struct {
	mu      sync.Mutex
	Mode    string
	Role    string
	Code    string
	State   *game.State
	cl      *Client
	subs    map[chan []byte]struct{}
	dsubs   map[chan string]struct{}
	dcl     *Direct
	Status  string
	Addr    string
	MyCards []cards.Card
	dir     string
	logPath string
	mem     *game.Memory
}

func NewApp(logPath string) *App {
	dir := ""
	if d, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(d, "Crave")
		os.MkdirAll(dir, 0o755)
	}
	a := &App{Role: "", State: game.NewState(""), subs: map[chan []byte]struct{}{}, Status: "Not connected", dir: dir}
	// الكروت بتفضل بعد ما البرنامج يقفل ويفتح.
	var deck game.State
	resume := false
	if a.loadFile("state.json", &deck) {
		if len(deck.Cards) > 0 {
			a.State.Cards = deck.Cards
		}
		// الاستكمال: لو كانوا في نص الليلة، البرنامج بيفتح على نفس الكارت.
		if deck.Phase == game.PhTurn || deck.Phase == game.PhReveal || deck.Phase == game.PhOpen ||
			(deck.Shape != "" && (deck.Phase == game.PhCard || deck.Phase == game.PhSecret || deck.Phase == game.PhThread)) {
			a.State = &deck
			a.Mode, a.Role = "local", "host"
			resume = true
		}
	}
	a.logPath = logPath
	if a.logPath == "" && dir != "" {
		a.logPath = filepath.Join(dir, "log.txt")
	}
	a.mem = game.NewMemory()
	if a.loadFile("memory.json", a.mem) == false {
		a.mem = game.NewMemory()
	}
	a.State.Mem = a.mem
	if resume {
		a.Logf("resumed at %s", a.State.Phase)
	}
	a.Logf("start app")
	return a
}

// logf بيكتب كل خطوة في ملف، عشان لو حاجة وقعت يبقى فيه سبب مكتوب.
func (a *App) Logf(format string, args ...any) {
	if a.logPath == "" {
		return
	}
	f, err := os.OpenFile(a.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

func (a *App) LogPath() string { return a.logPath }

// Leave: الخروج من الغرفة من غير ما يقفل البرنامج.
func (a *App) Leave() {
	a.mu.Lock()
	cl, dcl := a.cl, a.dcl
	a.cl, a.dcl = nil, nil
	a.Mode, a.Role, a.Code, a.Status = "", "", "", "Not connected"
	a.State = game.NewState("")
	a.MyCards = nil
	a.mu.Unlock()
	if cl != nil {
		cl.Stop()
	}
	if dcl != nil {
		dcl.Stop()
	}
	a.Logf("left room")
	a.push()
}

// dataDirHint: مكان الكروت والصور والإعدادات، ثابت مهما كان مكان الملف.
func dataDirHint() string {
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "Crave")
	}
	return ""
}

func (a *App) saveFile(name string, v any) {
	store.Save(a.dir, name, v)
}

func (a *App) loadFile(name string, v any) bool {
	return store.Load(a.dir, name, v)
}

func (a *App) persist() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if (a.Role == "host" || a.Mode == "local") && a.State != nil {
		a.saveFile("state.json", a.State)
	}
	if len(a.MyCards) > 0 {
		a.saveFile("mycards.json", a.MyCards)
	}
}

// visible: the state the screen gets. The game.Other one's pick stays hidden until the reveal.
func (a *App) visible() *game.State {
	st := a.State
	if st == nil {
		return nil
	}
	st.Refresh()
	if a.Mode == "local" {
		return st
	}
	cp := *st
	// مكتبة كل واحد لوحده: كروته هو، والمشترك بس.
	mine := a.Role
	if mine != "host" && mine != "guest" {
		mine = "host"
	}
	keep := make([]cards.Card, 0, len(st.Cards))
	for _, c := range st.Cards {
		if c.By == "cat" || c.By == mine || c.Shared {
			keep = append(keep, c)
		}
	}
	cp.Cards = keep
	cp.Refresh()
	cp.Intent = map[string]string{"host": "", "guest": ""}
	cp.Intent[mine] = st.Intent[mine]
	return &cp
}

func (a *App) push() {
	a.mu.Lock()
	payload, _ := json.Marshal(map[string]any{
		"mode": a.Mode, "role": a.Role, "code": a.Code, "status": a.Status,
		"state": a.visible(), "myCards": a.MyCards, "logPath": a.logPath,
		"hasSaved": a.HasSaved(), "photos": a.loadPhotos(),
		"catalogue": cards.Catalogue, "catGroups": cards.CatGroups, "beatOpts": a.beatOpts(), "themes": game.Themes, "types": cards.Types, "bodies": cards.Bodies, "nationalities": cards.Nationalities, "positions": cards.Positions, "questions": cards.Questions,
	})
	subs := make([]chan []byte, 0, len(a.subs))
	for ch := range a.subs {
		subs = append(subs, ch)
	}
	a.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- payload:
		default:
		}
	}
}

func (a *App) setStatus(s string) {
	a.mu.Lock()
	changed := a.Status != s
	a.Status = s
	a.mu.Unlock()
	if changed {
		a.Logf("status: %s", s)
	}
	a.push()
}

func (a *App) CreateRoom(name string) (string, error) {
	a.mu.Lock()
	if a.Role != "" && a.Mode != "local" {
		code := a.Code
		a.mu.Unlock()
		return code, errors.New("A room is already open")
	}
	// ليلة محفوظة على الجهاز ما تمنعش فتح غرفة
	a.Role, a.Mode, a.Code = "", "", ""
	code := newRoomCode()
	st := game.NewState(name)
	var saved game.State
	if a.loadFile("state.json", &saved) {
		st.Cards = saved.Cards
		st.Level = saved.Level
		st.Target = saved.Target
	}
	a.Role, a.Code, a.State = "host", code, st
	a.Mode = "host"
	a.cl = NewClient(code, "host")
	a.Status = "Connecting"
	a.Logf("room created %s topic %s", code, a.cl.Topic())
	a.mu.Unlock()
	a.persist()
	a.push()
	go a.cl.Run()
	go a.hostLoop()
	return code, nil
}

func (a *App) JoinRoom(code, name string) error {
	code = normalizeCode(code)
	if len(code) < 4 {
		return errors.New("Code too short")
	}
	a.mu.Lock()
	if a.Role != "" {
		a.mu.Unlock()
		return errors.New("You are already in a room")
	}
	a.Role, a.Code = "guest", code
	a.Mode = "guest"
	a.State = game.NewState("")
	a.State.Names["guest"] = name
	a.cl = NewClient(code, "guest")
	a.Status = "Connecting"
	var mine []cards.Card
	if a.loadFile("mycards.json", &mine) {
		a.MyCards = mine
	}
	a.mu.Unlock()
	a.Logf("joined room %s topic %s", code, topicFor(code))
	a.push()
	go a.cl.Run()
	go a.guestLoop()
	return nil
}

// StartServer: الغرفة بقت سيرفر جوّه البرنامج. مفيش أي خدمة في النص.
func (a *App) StartServer(name, addr string) (string, string, error) {
	a.mu.Lock()
	if a.Mode != "" {
		a.mu.Unlock()
		return "", "", errors.New("A game is already open")
	}
	code := newRoomCode()
	st := game.NewState(name)
	var saved game.State
	if a.loadFile("state.json", &saved) {
		st.Cards = saved.Cards
	}
	a.Mode, a.Role, a.Code, a.State = "server", "host", code, st
	a.cl = NewClient(code, "host") // للتشفير بس، مش بيوصل بأي خدمة
	a.cl.OnMessage = a.onGuestMessage
	a.Status = "Server running"
	handler := a.Handler()
	a.mu.Unlock()
	if addr == "" {
		addr = "0.0.0.0:47821"
	}
	srv := &http.Server{Addr: addr, Handler: handler}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		a.mu.Lock()
		a.Mode, a.Role = "", ""
		a.mu.Unlock()
		return "", "", err
	}
	go srv.Serve(ln)
	a.mu.Lock()
	a.Addr = ln.Addr().String()
	a.mu.Unlock()
	a.Logf("server mode on %s room %s", a.Addr, code)
	a.persist()
	a.push()
	return code, a.Addr, nil
}

// JoinDirect: الضيف بيتصل بالمضيف على طول.
func (a *App) JoinDirect(addr, code, name string) error {
	a.mu.Lock()
	if a.Mode != "" {
		a.mu.Unlock()
		return errors.New("You are already in a room")
	}
	a.Mode, a.Role, a.Code = "direct", "guest", normalizeCode(code)
	a.State = game.NewState("")
	a.State.Names["guest"] = name
	var mine []cards.Card
	if a.loadFile("mycards.json", &mine) {
		a.MyCards = mine
	}
	a.Status = "Reaching the host"
	a.mu.Unlock()
	d := NewDirect(addr, code)
	d.cl.OnMessage = func(msg map[string]any) { a.handleHostMsg(msg) }
	a.dcl = d
	go d.Run(func(ok bool, note string) {
		if ok {
			a.setStatus("Connected")
		} else {
			a.setStatus("Trying the host again")
		}
	})
	go func() {
		for {
			a.sendHello()
			time.Sleep(3 * time.Second)
		}
	}()
	a.Logf("joined direct %s room %s", addr, a.Code)
	a.push()
	return nil
}

func (a *App) handleHostMsg(msg map[string]any) {
	if t, _ := msg["t"].(string); t != "state" {
		return
	}
	raw, _ := json.Marshal(msg["s"])
	var st game.State
	if json.Unmarshal(raw, &st) != nil {
		return
	}
	a.mu.Lock()
	if a.State != nil && st.Seq < a.State.Seq {
		a.mu.Unlock()
		return
	}
	a.State = &st
	a.mu.Unlock()
	a.push()
}

// StartLocal: لعب على نفس الجهاز، من غير نت خالص.
func (a *App) StartLocal(n1, n2 string) error {
	a.mu.Lock()
	if a.Mode != "" {
		a.mu.Unlock()
		return errors.New("A game is already open")
	}
	st := game.NewState(n1)
	st.Names["guest"] = n2
	var saved game.State
	if a.loadFile("state.json", &saved) {
		st.Cards = saved.Cards
	}
	a.Mode, a.Role, a.State, a.Code = "local", "local", st, ""
	a.Status = "Local"
	a.mu.Unlock()
	a.Logf("local mode started")
	a.persist()
	a.push()
	return nil
}

// ResumeLast: بيكمّل آخر سهرة محفوظة، ويفتح غرفة جديدة بنفس الحالة.
func (a *App) ResumeLast() (string, error) {
	var saved game.State
	if !a.loadFile("state.json", &saved) || !saved.Rolled {
		return "", errors.New("No saved night")
	}
	a.mu.Lock()
	if a.Mode != "" {
		a.mu.Unlock()
		return "", errors.New("A game is already open")
	}
	code := newRoomCode()
	saved.Seq = 0
	a.Mode, a.Role, a.Code, a.State = "host", "host", code, &saved
	a.cl = NewClient(code, "host")
	a.Status = "Connecting"
	a.mu.Unlock()
	a.Logf("resumed session into room %s", code)
	a.persist()
	a.push()
	go a.cl.Run()
	go a.hostLoop()
	return code, nil
}

// SwitchLocal: لو النت قطع، بنكمّل على نفس الجهاز بنفس الحالة.
func (a *App) SwitchLocal() {
	a.mu.Lock()
	if a.cl != nil {
		a.cl.Stop()
		a.cl = nil
	}
	a.Mode, a.Role, a.Status = "local", "local", "Local"
	a.mu.Unlock()
	a.Logf("switched to local mode")
	a.persist()
	a.push()
}

func (a *App) HasSaved() bool {
	var saved game.State
	return a.loadFile("state.json", &saved) && saved.Rolled
}

func (a *App) onGuestMessage(msg map[string]any) {
	t, _ := msg["t"].(string)
	switch t {
	case "act":
		raw, _ := json.Marshal(msg["a"])
		var act game.Action
		if json.Unmarshal(raw, &act) != nil {
			return
		}
		a.mu.Lock()
		err := a.State.Apply("guest", act)
		if err == nil {
			a.State.Seq++
		}
		a.mu.Unlock()
		if err == nil {
			a.persist()
			a.broadcastState()
			a.push()
		}
	case "hello":
		name, _ := msg["name"].(string)
		a.mu.Lock()
		if name != "" {
			a.State.Names["guest"] = name
		}
		if cs, ok := msg["cards"]; ok {
			raw, _ := json.Marshal(cs)
			var cards []cards.Card
			if json.Unmarshal(raw, &cards) == nil && len(cards) > 0 {
				a.State.Apply("guest", game.Action{Kind: "cards", Cards: cards})
			}
		}
		a.mu.Unlock()
		a.persist()
		a.broadcastState()
		a.push()
	}
}

func (a *App) hostLoop() {
	cl := a.cl
	if cl == nil {
		return
	}
	cl.OnStatus = func(ok bool, note string) {
		if ok {
			a.setStatus("Connected")
		} else {
			a.setStatus("Trying to reconnect")
		}
	}
	cl.OnMessage = a.onGuestMessage
	for {
		time.Sleep(3 * time.Second)
		a.mu.Lock()
		cur := a.cl
		a.mu.Unlock()
		if cur != cl {
			return
		}
		a.broadcastState()
	}
}

func (a *App) broadcastState() {
	a.mu.Lock()
	st := a.State
	cl := a.cl
	a.mu.Unlock()
	if cl == nil || st == nil {
		return
	}
	msg := map[string]any{"t": "state", "s": st}
	if cl != nil && a.Mode == "server" {
		envs, err := cl.envelopes(msg)
		if err == nil {
			a.mu.Lock()
			subs := make([]chan string, 0, len(a.dsubs))
			for ch := range a.dsubs {
				subs = append(subs, ch)
			}
			a.mu.Unlock()
			for _, e := range envs {
				for _, ch := range subs {
					select {
					case ch <- e:
					default:
					}
				}
			}
			return
		}
	}
	cl.Send(msg)
}

func (a *App) guestLoop() {
	cl := a.cl
	if cl == nil {
		return
	}
	cl.OnStatus = func(ok bool, note string) {
		if ok {
			a.setStatus("Connected")
		} else {
			a.setStatus("Trying to reconnect")
		}
	}
	cl.OnMessage = func(msg map[string]any) {
		if t, _ := msg["t"].(string); t != "state" {
			return
		}
		raw, _ := json.Marshal(msg["s"])
		var st game.State
		if json.Unmarshal(raw, &st) != nil {
			return
		}
		a.mu.Lock()
		if a.State != nil && st.Seq < a.State.Seq {
			a.mu.Unlock()
			return
		}
		a.State = &st
		a.mu.Unlock()
		a.push()
	}
	for {
		a.sendHello()
		time.Sleep(3 * time.Second)
		a.mu.Lock()
		cur := a.cl
		a.mu.Unlock()
		if cur != cl {
			return
		}
	}
}

func (a *App) sendHello() {
	a.mu.Lock()
	name := a.State.Names["guest"]
	cards := a.MyCards
	cl := a.cl
	a.mu.Unlock()
	if a.dcl != nil {
		a.dcl.Send(map[string]any{"t": "hello", "name": name, "cards": cards})
		return
	}
	if cl == nil {
		return
	}
	cl.Send(map[string]any{"t": "hello", "name": name, "cards": cards})
}

func (a *App) Act(act game.Action) error {
	a.mu.Lock()
	if a.Mode == "local" {
		actor := act.As
		switch act.Kind {
		case "roll", "reset":
			actor = "host"
		case "pick", "verdict", "level", "flipreq", "flipagree":
			if actor == "" {
				actor = a.State.Master
			}
		case "cards", "delcard", "name", "target":
			if actor == "" {
				actor = "host"
			}
		}
		err := a.State.Apply(actor, act)
		done := a.State.Phase == game.PhEnd
		marks := a.State.Marks
		played := append([]string(nil), a.State.Played...)
		a.mu.Unlock()
		if err != nil {
			return err
		}
		if done {
			_ = played
			_ = marks
			a.mem.Nights++
			a.saveFile("memory.json", a.mem)
			a.mu.Lock()
			a.State.Marks = map[string]int{}
			a.mu.Unlock()
		}
		a.persist()
		a.push()
		return nil
	}
	role := a.Role
	cl := a.cl
	if role == "" || (cl == nil && a.dcl == nil) {
		a.mu.Unlock()
		return errors.New("No room")
	}
	if role == "host" {
		err := a.State.Apply("host", act)
		if err == nil {
			a.State.Seq++
		}
		a.mu.Unlock()
		if err != nil {
			return err
		}
		a.persist()
		a.broadcastState()
		a.push()
		return nil
	}
	if act.Kind == "cards" {
		a.MyCards = append(a.MyCards, act.Cards...)
	}
	a.mu.Unlock()
	if a.dcl != nil {
		a.persist()
		return a.dcl.Send(map[string]any{"t": "act", "a": act})
	}
	a.persist()
	return cl.Send(map[string]any{"t": "act", "a": act})
}

func (a *App) beatOpts() game.BeatOptions {
	if a.State == nil || a.State.Phase != game.PhTurn {
		return game.BeatOptions{}
	}
	return a.State.BeatOptions()
}

func (a *App) snapshot() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, _ := json.Marshal(map[string]any{
		"mode": a.Mode, "role": a.Role, "code": a.Code, "status": a.Status,
		"state": a.visible(), "myCards": a.MyCards, "logPath": a.logPath,
		"hasSaved": a.HasSaved(), "photos": a.loadPhotos(),
		"version": BuildVersion, "catalogue": cards.Catalogue, "catGroups": cards.CatGroups, "beatOpts": a.beatOpts(),
		"themes": game.Themes, "types": cards.Types, "bodies": cards.Bodies, "nationalities": cards.Nationalities, "positions": cards.Positions,
	})
	return b
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(ui.IndexPage()))
	})
	mux.Handle("/audio/", http.StripPrefix("/audio/", ui.AudioHandler()))
	mux.Handle("/img/", http.StripPrefix("/img/", ui.ImgHandler()))
	mux.HandleFunc("/g", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		code, cl := a.Code, a.cl
		a.mu.Unlock()
		if r.URL.Query().Get("code") != code || cl == nil {
			http.Error(w, "forbidden", 403)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
		if err != nil {
			http.Error(w, "bad", 400)
			return
		}
		cl.HandleOne(body)
		w.WriteHeader(204)
	})
	mux.HandleFunc("/gstream", func(w http.ResponseWriter, r *http.Request) {
		a.mu.Lock()
		code := a.Code
		a.mu.Unlock()
		if r.URL.Query().Get("code") != code {
			http.Error(w, "forbidden", 403)
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no flush", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := make(chan string, 32)
		a.mu.Lock()
		if a.dsubs == nil {
			a.dsubs = map[chan string]struct{}{}
		}
		a.dsubs[ch] = struct{}{}
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			delete(a.dsubs, ch)
			a.mu.Unlock()
		}()
		fl.Flush()
		for {
			select {
			case e := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", e)
				fl.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/api/leave", func(w http.ResponseWriter, r *http.Request) {
		a.Leave()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/photo/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/photo/")
		if id == "" || strings.ContainsAny(id, "/\\") {
			http.NotFound(w, r)
			return
		}
		a.ServePhoto(w, r, id)
	})
	mux.HandleFunc("/api/photo", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
			Data string `json:"data"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 20*1024*1024)).Decode(&in); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		raw, err := b64decode(in.Data)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "bad image data"})
			return
		}
		p, err := a.AddPhoto(in.Name, raw)
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "photo": p})
	})
	mux.HandleFunc("/api/photo/del", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		err := a.DeletePhoto(in.ID)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(a.snapshot())
	})
	mux.HandleFunc("/api/stream", func(w http.ResponseWriter, r *http.Request) {
		fl, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "no flush", 500)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch := make(chan []byte, 8)
		a.mu.Lock()
		a.subs[ch] = struct{}{}
		a.mu.Unlock()
		defer func() {
			a.mu.Lock()
			delete(a.subs, ch)
			a.mu.Unlock()
		}()
		fmt.Fprintf(w, "data: %s\n\n", a.snapshot())
		fl.Flush()
		for {
			select {
			case b := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", b)
				fl.Flush()
			case <-r.Context().Done():
				return
			}
		}
	})
	mux.HandleFunc("/api/room", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mode string `json:"mode"`
			Code string `json:"code"`
			Name string `json:"name"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		var err error
		if req.Mode == "create" {
			_, err = a.CreateRoom(strings.TrimSpace(req.Name))
		} else {
			err = a.JoinRoom(req.Code, strings.TrimSpace(req.Name))
		}
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "code": a.Code})
	})
	mux.HandleFunc("/api/local", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mode string `json:"mode"`
			N1   string `json:"n1"`
			N2   string `json:"n2"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if req.Mode == "switch" {
			a.SwitchLocal()
			json.NewEncoder(w).Encode(map[string]any{"ok": true})
			return
		}
		if err := a.StartLocal(req.N1, req.N2); err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/resume", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		code, err := a.ResumeLast()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "code": code})
	})
	mux.HandleFunc("/api/act", func(w http.ResponseWriter, r *http.Request) {
		var act game.Action
		if err := json.NewDecoder(r.Body).Decode(&act); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		err := a.Act(act)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"ok": true})
	})
	return mux
}
