package main

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"

	"github.com/coder/websocket"
	"github.com/creack/pty"
)

type controlMsg struct {
	Type string `json:"t"`
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

//go:embed public/*
var publicFS embed.FS

const (
	listenAddr  = "127.0.0.1:9876"
	imageName   = "pier-sandbox"
	volumeName  = "pier-data"
)

func main() {
	repo := os.Getenv("PIER_REPO")
	if repo == "" {
		log.Fatal("PIER_REPO env var required (absolute path to repo)")
	}

	sub, err := fs.Sub(publicFS, "public")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/pty", ptyHandler(repo))

	log.Printf("pier listening on http://%s  (repo=%s)", listenAddr, repo)
	log.Fatal(http.ListenAndServe(listenAddr, mux))
}

func ptyHandler(repo string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{listenAddr},
		})
		if err != nil {
			log.Printf("ws accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusInternalError, "internal error")

		ctx := r.Context()
		home := os.Getenv("HOME")

		cmd := exec.Command("docker", "run", "--rm", "-it",
			"-v", repo+":/workspace",
			"-v", home+"/.claude:/host-claude:ro",
			"-v", home+"/.claude.json:/host-claude.json:ro",
			"-v", volumeName+":/home/claude/.claude",
			"-e", "HOST_HOME="+home,
			imageName,
		)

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

		// PTY -> WS
		go func() {
			buf := make([]byte, 4096)
			for {
				n, err := ptmx.Read(buf)
				if err != nil {
					if !errors.Is(err, fs.ErrClosed) {
						log.Printf("pty read: %v", err)
					}
					conn.Close(websocket.StatusNormalClosure, "container exited")
					return
				}
				if err := conn.Write(ctx, websocket.MessageBinary, buf[:n]); err != nil {
					return
				}
			}
		}()

		// WS -> PTY. Binary = raw input bytes; Text = JSON control msg (resize).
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
