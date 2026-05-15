package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os/exec"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

type controlMsg struct {
	Type string `json:"t"`
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

func wsPTYHandler(s *State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		sess, ok := s.FindSession(id)
		if !ok {
			http.Error(w, "session not found", http.StatusNotFound)
			return
		}
		if !dockerRunning(sess.Container) {
			http.Error(w, "container not running", http.StatusConflict)
			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{listenAddr},
		})
		if err != nil {
			log.Printf("ws accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusInternalError, "internal error")

		ctx := r.Context()
		cmd := exec.Command("docker", "attach", sess.Container)
		ptmx, err := pty.Start(cmd)
		if err != nil {
			log.Printf("pty start: %v", err)
			conn.Close(websocket.StatusInternalError, "pty start failed")
			return
		}
		defer func() {
			_ = ptmx.Close()
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}()

		go func() {
			buf := make([]byte, 4096)
			for {
				n, err := ptmx.Read(buf)
				if err != nil {
					if !errors.Is(err, fs.ErrClosed) {
						log.Printf("pty read (sess %s): %v", sess.ID, err)
					}
					conn.Close(websocket.StatusNormalClosure, "detached")
					return
				}
				if err := conn.Write(ctx, websocket.MessageBinary, buf[:n]); err != nil {
					return
				}
			}
		}()

		for {
			msgType, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			switch msgType {
			case websocket.MessageBinary:
				if _, err := ptmx.Write(data); err != nil {
					return
				}
			case websocket.MessageText:
				var ctl controlMsg
				if err := json.Unmarshal(data, &ctl); err != nil {
					continue
				}
				if ctl.Type == "resize" && ctl.Cols > 0 && ctl.Rows > 0 {
					_ = pty.Setsize(ptmx, &pty.Winsize{Rows: ctl.Rows, Cols: ctl.Cols})
				}
			}
		}
	}
}
