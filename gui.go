package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/needl3/conways-game-of-life/config"
	"github.com/needl3/conways-game-of-life/world"
	"github.com/rs/zerolog/log"
)

//go:embed static/index.html
var staticFiles embed.FS

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type GameState struct {
	Generation uint     `json:"generation"`
	Population uint     `json:"population"`
	Rows       uint     `json:"rows"`
	Cols       uint     `json:"cols"`
	Cells      [][]bool `json:"cells"`
}

type CellClick struct {
	Action string `json:"action"`
	Row    uint   `json:"row"`
	Col    uint   `json:"col"`
}

func runGUI(cfg *config.Config, r, c uint) {
	m := world.NewWorld(r, c)
	m.Silent = true
	m.Seed(cfg.LoadAliveCells())

	var mu sync.Mutex
	var clients []*websocket.Conn
	paused := false

	http.HandleFunc("/ws", func(w http.ResponseWriter, req *http.Request) {
		conn, err := upgrader.Upgrade(w, req, nil)
		if err != nil {
			log.Error().Err(err).Msg("WebSocket upgrade failed")
			return
		}
		mu.Lock()
		clients = append(clients, conn)
		mu.Unlock()

		go func() {
			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				var click CellClick
				if json.Unmarshal(msg, &click) == nil {
					mu.Lock()
					switch click.Action {
					case "pause":
						paused = true
					case "resume":
						paused = false
					case "cell":
						m.SetAlive(click.Row, click.Col)
					}
					mu.Unlock()
				}
			}
		}()
	})

	http.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		data, _ := staticFiles.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	port := 8080
	go func() {
		fmt.Printf("GUI running at http://localhost:%d\n", port)
		fmt.Println("Open this URL in your Windows browser.")
		if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
			log.Fatal().Err(err).Msg("HTTP server failed")
		}
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	waitInterval := time.Duration(1000/cfg.Settings.Fps) * time.Millisecond
	for {
		mu.Lock()
		if !paused {
			m.Next()
		}
		state := GameState{
			Generation: m.Generation(),
			Population: m.Population(),
			Rows:       r,
			Cols:       c,
			Cells:      m.AliveCells(),
		}
		mu.Unlock()
		data, _ := json.Marshal(state)

		mu.Lock()
		alive := clients[:0]
		for _, conn := range clients {
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				conn.Close()
			} else {
				alive = append(alive, conn)
			}
		}
		clients = alive
		mu.Unlock()

		time.Sleep(waitInterval)
	}
}
