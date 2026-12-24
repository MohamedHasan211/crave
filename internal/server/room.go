package server

import (
	"bufio"
	"bytes"
	"compress/flate"
	"crave/internal/game"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Relay: خدمات عامة بتوصّل الرسايل، ومابتشوفش غير حروف مش مفهومة.
// فيه أكتر من واحدة، ولو واحدة وقعت بنروح للي بعدها.
var relays = []string{
	"https://ntfy.sh",
	"https://ntfy.envs.net",
	"https://ntfy.adminforge.de",
	"https://ntfy.mzte.de",
}

const chunkSize = 2400

func normalizeCode(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '-' || r == '_' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func topicFor(code string) string {
	sum := sha256.Sum256([]byte("crave-topic|" + normalizeCode(code)))
	return "crave-" + hex.EncodeToString(sum[:])[:22]
}

// pbkdf2Key: PBKDF2-HMAC-SHA256 (RFC 8018) من غير مكتبات برة.
func pbkdf2Key(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hLen := prf.Size()
	blocks := (keyLen + hLen - 1) / hLen
	dk := make([]byte, 0, blocks*hLen)
	var idx [4]byte
	for b := 1; b <= blocks; b++ {
		prf.Reset()
		prf.Write(salt)
		binary.BigEndian.PutUint32(idx[:], uint32(b))
		prf.Write(idx[:])
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for n := 2; n <= iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for i := range t {
				t[i] ^= u[i]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func keyFromCode(code string) []byte {
	return pbkdf2Key([]byte("beina-key|"+normalizeCode(code)), []byte("beina-salt-v1"), 60000, 32)
}

func deflate(b []byte) []byte {
	var buf bytes.Buffer
	w, _ := flate.NewWriter(&buf, flate.BestCompression)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

func inflate(b []byte) ([]byte, error) {
	r := flate.NewReader(bytes.NewReader(b))
	defer r.Close()
	return io.ReadAll(r)
}

func seal(key, plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, nil), nil
}

func openSealed(key, ct []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ct) < gcm.NonceSize() {
		return nil, errors.New("message too short")
	}
	return gcm.Open(nil, ct[:gcm.NonceSize()], ct[gcm.NonceSize():], nil)
}

type envelope struct {
	V   int    `json:"v"`
	Sid string `json:"s"`
	Mid string `json:"m"`
	I   int    `json:"i"`
	N   int    `json:"n"`
	D   string `json:"d"`
}

type Client struct {
	code  string
	topic string
	key   []byte
	sid   string
	Role  string

	mu     sync.Mutex
	parts  map[string]map[int]string
	totals map[string]int
	last   map[string]time.Time

	OnMessage func(msg map[string]any)
	OnStatus  func(ok bool, note string)

	httpPub  *http.Client
	relayIdx int32
	stop     chan struct{}
	once     sync.Once
	posted   int
	got      int
	mq       *mqttConn
	mqMode   int32 // 1 = mqtt شغال، 0 = ntfy
}

func NewClient(code, role string) *Client {
	code = normalizeCode(code)
	return &Client{
		code:    code,
		topic:   topicFor(code),
		key:     keyFromCode(code),
		sid:     game.NewID(),
		Role:    role,
		parts:   map[string]map[int]string{},
		totals:  map[string]int{},
		last:    map[string]time.Time{},
		httpPub: &http.Client{Timeout: 12 * time.Second},
		stop:    make(chan struct{}),
	}
}

// postObserver للاختبارات: بيشوف اللي بيتبعت للـrelay.
var postObserver func(string)

func (c *Client) base() string {
	i := int(atomic.LoadInt32(&c.relayIdx)) % len(relays)
	if i < 0 {
		i = 0
	}
	return relays[i]
}

func (c *Client) nextRelay() {
	atomic.AddInt32(&c.relayIdx, 1)
}

func (c *Client) post(body string) error {
	if postObserver != nil {
		postObserver(body)
	}
	err := c.postOnce(body)
	if err == nil {
		return nil
	}
	c.nextRelay()
	return c.postOnce(body)
}

func (c *Client) postOnce(body string) error {
	req, err := http.NewRequest("POST", c.base()+"/"+c.topic, strings.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	resp, err := c.httpPub.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return errors.New("relay status " + resp.Status)
	}
	return nil
}

// Send بيشفّر الرسالة ويقسّمها لو كبيرة وبيبعتّها.
func (c *Client) Send(msg map[string]any) error {
	plain, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	ct, err := seal(c.key, deflate(plain))
	if err != nil {
		return err
	}
	b64 := base64.StdEncoding.EncodeToString(ct)
	mid := game.NewID()
	n := (len(b64) + chunkSize - 1) / chunkSize
	if n == 0 {
		n = 1
	}
	for i := 0; i < n; i++ {
		end := (i + 1) * chunkSize
		if end > len(b64) {
			end = len(b64)
		}
		env := envelope{V: 1, Sid: c.sid, Mid: mid, I: i, N: n, D: b64[i*chunkSize : end]}
		body, _ := json.Marshal(env)
		var lastErr error
		for attempt := 0; attempt < 3; attempt++ {
			c.mu.Lock()
			m := c.mq
			c.mu.Unlock()
			if m != nil {
				lastErr = m.Publish(c.topic, []byte(body))
			} else {
				lastErr = c.post(string(body))
			}
			if lastErr == nil {
				break
			}
			time.Sleep(time.Duration(250*(attempt+1)) * time.Millisecond)
		}
		if lastErr != nil {
			return lastErr
		}
		if n > 1 {
			time.Sleep(70 * time.Millisecond)
		}
	}
	c.mu.Lock()
	c.posted++
	c.mu.Unlock()
	return nil
}

// HandleOne بتستقبل رسالة خام من الـrelay.
func (c *Client) HandleOne(raw []byte) {
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil || env.V != 1 || env.D == "" {
		return
	}
	if env.Sid == c.sid {
		return
	}
	c.mu.Lock()
	if env.N <= 1 {
		c.mu.Unlock()
		c.deliver(env.D)
		return
	}
	parts, ok := c.parts[env.Mid]
	if !ok {
		parts = map[int]string{}
		c.parts[env.Mid] = parts
	}
	parts[env.I] = env.D
	c.totals[env.Mid] = env.N
	c.last[env.Mid] = time.Now()
	full := ""
	complete := true
	for i := 0; i < env.N; i++ {
		p, ok := parts[i]
		if !ok {
			complete = false
			break
		}
		full += p
	}
	if complete {
		delete(c.parts, env.Mid)
		delete(c.totals, env.Mid)
		delete(c.last, env.Mid)
	}
	c.mu.Unlock()
	if complete {
		c.deliver(full)
	}
}

func (c *Client) deliver(b64 string) {
	ct, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return
	}
	plain, err := openSealed(c.key, ct)
	if err != nil {
		return
	}
	raw, err := inflate(plain)
	if err != nil {
		return
	}
	var msg map[string]any
	if err := json.Unmarshal(raw, &msg); err != nil {
		return
	}
	c.mu.Lock()
	c.got++
	c.mu.Unlock()
	if c.OnMessage != nil {
		c.OnMessage(msg)
	}
}

// Run بيفضل سامع على طول، وبيعيد الوصل لو قطع.
func (c *Client) Run() {
	fails := 0
	for {
		select {
		case <-c.stop:
			return
		default:
		}
		if fails < 3 {
			if err := c.mqttSession(); err == nil {
				return
			}
			fails++
			if c.OnStatus != nil {
				c.OnStatus(false, "mqtt")
			}
			select {
			case <-c.stop:
				return
			case <-time.After(time.Duration(fails) * time.Second):
			}
			continue
		}
		// خط تاني: الخدمة العامة القديمة.
		c.stream()
		select {
		case <-c.stop:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// mqttSession: بيوصل بوسيط MQTT، ويقرأ لحد ما الاتصال يقع.
func (c *Client) mqttSession() error {
	for _, broker := range mqttBrokers {
		select {
		case <-c.stop:
			return nil
		default:
		}
		m, err := mqttDial(broker, "beina-"+c.sid)
		if err != nil {
			continue
		}
		if err := m.Subscribe(c.topic); err != nil {
			m.Close()
			continue
		}
		c.mu.Lock()
		c.mq = m
		c.mu.Unlock()
		atomic.StoreInt32(&c.mqMode, 1)
		if c.OnStatus != nil {
			c.OnStatus(true, broker)
		}
		// أول رسالة بعد الاشتراك بتأكد إن القناة شغالة فعلًا.
		go func() {
			select {
			case <-c.stop:
				return
			case <-time.After(20 * time.Second):
				atomic.StoreInt32(&c.mqMode, 2)
			}
		}()
		err = m.ReadLoop(func(raw []byte) { c.HandleOne(raw) })
		c.mu.Lock()
		if c.mq == m {
			c.mq = nil
		}
		c.mu.Unlock()
		m.Close()
		if err == nil {
			return nil
		}
		return err
	}
	return errors.New("mqtt: no broker")
}

func (c *Client) stream() {
	req, err := http.NewRequest("GET", c.base()+"/"+c.topic+"/sse?since=10m", nil)
	if err != nil {
		return
	}
	req.Header.Set("Accept", "text/event-stream")
	cl := &http.Client{Timeout: 0}
	resp, err := cl.Do(req)
	if err != nil {
		c.nextRelay()
		if c.OnStatus != nil {
			c.OnStatus(false, err.Error())
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		c.nextRelay()
		if c.OnStatus != nil {
			c.OnStatus(false, resp.Status)
		}
		return
	}
	if c.OnStatus != nil {
		c.OnStatus(true, "")
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev struct {
			Event   string `json:"event"`
			Message string `json:"message"`
		}
		if json.Unmarshal([]byte(line[6:]), &ev) != nil {
			continue
		}
		if ev.Event == "message" && ev.Message != "" {
			c.HandleOne([]byte(ev.Message))
		}
	}
}

func (c *Client) Stop() {
	c.once.Do(func() { close(c.stop) })
}

func (c *Client) Stats() (posted, got int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.posted, c.got
}

func (c *Client) Topic() string { return c.topic }

func (c *Client) Relay() string { return c.base() }
