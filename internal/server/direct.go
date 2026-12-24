package server

import (
	"bufio"
	"crave/internal/game"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Direct: اتصال مباشر بين الجهازين من غير أي خدمة في النص.
// المضيف بيشغّل سيرفر جوّه البرنامج، والضيف بيتصل بعنوانه.
type Direct struct {
	base string
	code string
	cl   *Client
	http *http.Client
	stop chan struct{}
	once bool
}

func NewDirect(base, code string) *Direct {
	base = strings.TrimRight(base, "/")
	if !strings.HasPrefix(base, "http") {
		base = "http://" + base
	}
	return &Direct{
		base: base,
		code: normalizeCode(code),
		cl:   NewClient(code, "guest"),
		http: &http.Client{Timeout: 12 * time.Second},
		stop: make(chan struct{}),
	}
}

func (d *Direct) Send(msg map[string]any) error {
	envs, err := d.cl.envelopes(msg)
	if err != nil {
		return err
	}
	for _, e := range envs {
		req, err := http.NewRequest("POST", d.base+"/g?code="+d.code, strings.NewReader(e))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "text/plain; charset=utf-8")
		resp, err := d.http.Do(req)
		if err != nil {
			return err
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 300 {
			return errors.New("server status " + resp.Status)
		}
		time.Sleep(40 * time.Millisecond)
	}
	return nil
}

func (d *Direct) Run(onStatus func(bool, string)) {
	for {
		select {
		case <-d.stop:
			return
		default:
		}
		err := d.stream(func() {
			if onStatus != nil {
				onStatus(true, "")
			}
		})
		if onStatus != nil {
			onStatus(false, fmt.Sprint(err))
		}
		select {
		case <-d.stop:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (d *Direct) stream(onOpen func()) error {
	req, err := http.NewRequest("GET", d.base+"/gstream?code="+d.code, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	cl := &http.Client{Timeout: 0}
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return errors.New(resp.Status)
	}
	if onOpen != nil {
		onOpen()
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		d.cl.HandleOne([]byte(strings.TrimPrefix(line, "data: ")))
	}
	return nil
}

func (d *Direct) Stop() {
	if !d.once {
		d.once = true
		close(d.stop)
	}
}

// envelopes: تشفير وتقسيم رسالة واحدة لقطع جاهزة للإرسال.
func (c *Client) envelopes(msg map[string]any) ([]string, error) {
	plain, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	ct, err := seal(c.key, deflate(plain))
	if err != nil {
		return nil, err
	}
	b64 := base64.StdEncoding.EncodeToString(ct)
	mid := game.NewID()
	n := (len(b64) + chunkSize - 1) / chunkSize
	if n == 0 {
		n = 1
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		end := (i + 1) * chunkSize
		if end > len(b64) {
			end = len(b64)
		}
		env := envelope{V: 1, Sid: c.sid, Mid: mid, I: i, N: n, D: b64[i*chunkSize : end]}
		body, _ := json.Marshal(env)
		out = append(out, string(body))
	}
	return out, nil
}
