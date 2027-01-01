package room

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"golang.org/x/time/rate"
)

const (
	pingEvery = 20 * time.Second
	timeout   = 10 * time.Second
)

type message struct {
	Type  string `json:"type"` // state, error or closed
	State *State `json:"state,omitempty"`
	Error string `json:"error,omitempty"`
}

// Serve upgrades the request and runs the connection until it drops. The first
// message carries the tokens, which keeps them out of URLs and logs. No cookies
// are used, so the origin does not matter.
func (r *Room) Serve(rw http.ResponseWriter, req *http.Request) {
	c, err := websocket.Accept(rw, req, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(4096)
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()

	var hello struct {
		PlayerToken string `json:"playerToken"`
		HostToken   string `json:"hostToken"`
		Browser     string `json:"browser"`
	}
	first, stop := context.WithTimeout(ctx, timeout)
	err = wsjson.Read(first, c, &hello)
	stop()
	if err != nil {
		return
	}
	w, err := r.Watch(hello.PlayerToken, hello.HostToken, hello.Browser)
	if err != nil {
		send(ctx, c, message{Type: "closed", Error: err.Error()})
		c.Close(websocket.StatusNormalClosure, "")
		return
	}
	defer w.Close()

	errs := make(chan string, 8)
	go func() {
		defer cancel()
		w.read(ctx, c, errs)
	}()
	w.write(ctx, c, errs)
}

func send(ctx context.Context, c *websocket.Conn, m message) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return wsjson.Write(ctx, c, m)
}

func (w *Watcher) read(ctx context.Context, c *websocket.Conn, errs chan<- string) {
	pace := rate.NewLimiter(10, 20)
	for pace.Wait(ctx) == nil {
		var a Action
		if wsjson.Read(ctx, c, &a) != nil {
			return
		}
		if err := w.Do(a); err != nil {
			select {
			case errs <- err.Error():
			case <-ctx.Done():
				return
			}
		}
	}
}

// write sends the newest state after changes. A slow phone skips the states in
// between instead of holding up the room.
func (w *Watcher) write(ctx context.Context, c *websocket.Conn, errs <-chan string) {
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case e := <-errs:
			err = send(ctx, c, message{Type: "error", Error: e})
		case <-w.changed:
			s, ok := w.State()
			if !ok {
				send(ctx, c, message{Type: "closed", Error: ErrNotFound.Error()})
				c.Close(websocket.StatusNormalClosure, "")
				return
			}
			err = send(ctx, c, message{Type: "state", State: s})
		case <-ping.C:
			p, cancel := context.WithTimeout(ctx, timeout)
			err = c.Ping(p)
			cancel()
		}
		if err != nil {
			return
		}
	}
}
