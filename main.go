package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// ============ ESTADO DO JOGO ============

type histEntry struct {
	M   Move
	U   Undo
	San string
}

type Game struct {
	mu          sync.Mutex
	S           *State
	Level       int
	PlayerColor byte
	History     []histEntry
	Reps        map[string]int
	Over        bool
	Status      string
}

var game = &Game{}

func (g *Game) posKey() string {
	var b strings.Builder
	for _, p := range g.S.B {
		if p == 0 {
			b.WriteByte('.')
		} else {
			b.WriteByte(p)
		}
	}
	b.WriteByte(g.S.Turn)
	for _, c := range g.S.Castle {
		if c {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	fmt.Fprintf(&b, "%d", g.S.Ep)
	return b.String()
}

func (g *Game) reset(level int, color byte) {
	g.S = NewState()
	g.Level = level
	g.PlayerColor = color
	g.History = nil
	g.Reps = map[string]int{}
	g.Reps[g.posKey()] = 1
	g.Over = false
	g.Status = fmt.Sprintf("Partida contra %s. Brancas começam.", Levels[level].Name)
	if color == 'b' {
		g.aiMove()
	}
}

func (g *Game) apply(m Move) {
	legal := g.S.LegalMoves()
	san := SAN(g.S, m, legal)
	u := g.S.Make(m)
	g.History = append(g.History, histEntry{m, u, san})
	g.Reps[g.posKey()]++
}

// retorna true se o jogo terminou
func (g *Game) checkEnd() bool {
	legal := g.S.LegalMoves()
	if len(legal) == 0 {
		g.Over = true
		if g.S.InCheck(g.S.Turn) {
			if g.S.Turn == g.PlayerColor {
				g.Status = fmt.Sprintf("Xeque-mate. %s venceu desta vez.", Levels[g.Level].Name)
			} else {
				g.Status = fmt.Sprintf("Xeque-mate! Você venceu o nível %d. ♛", g.Level+1)
			}
		} else {
			g.Status = "Empate por afogamento."
		}
		return true
	}
	if g.S.Half >= 100 {
		g.Over = true
		g.Status = "Empate pela regra dos 50 lances."
		return true
	}
	if g.Reps[g.posKey()] >= 3 {
		g.Over = true
		g.Status = "Empate por repetição tripla."
		return true
	}
	// material insuficiente (básico)
	minor := 0
	other := 0
	for _, p := range g.S.B {
		if p == 0 || lower(p) == 'k' {
			continue
		}
		if lower(p) == 'b' || lower(p) == 'n' {
			minor++
		} else {
			other++
		}
	}
	if other == 0 && minor <= 1 {
		g.Over = true
		g.Status = "Empate por material insuficiente."
		return true
	}
	return false
}

func (g *Game) aiMove() {
	if g.Over {
		return
	}
	m, ok := AIBestMove(g.S, g.Level)
	if !ok {
		g.checkEnd()
		return
	}
	g.apply(m)
	if !g.checkEnd() {
		if g.S.InCheck(g.PlayerColor) {
			g.Status = "Xeque! Sua vez."
		} else {
			g.Status = "Sua vez."
		}
	}
}

// ============ API JSON ============

type stateJSON struct {
	Board    string   `json:"board"`
	Turn     string   `json:"turn"`
	Player   string   `json:"player"`
	Legal    []string `json:"legal"`
	History  []string `json:"history"`
	CapMe    string   `json:"capMe"`
	CapAI    string   `json:"capAI"`
	LastFrom int      `json:"lastFrom"`
	LastTo   int      `json:"lastTo"`
	CheckSq  int      `json:"checkSq"`
	Over     bool     `json:"over"`
	Status   string   `json:"status"`
	Level    int      `json:"level"`
}

var glyph = map[byte]string{'k': "♚", 'q': "♛", 'r': "♜", 'b': "♝", 'n': "♞", 'p': "♟"}

func moveStr(m Move) string {
	s := sqName(m.From) + sqName(m.To)
	if m.Promo != 0 {
		s += string(m.Promo)
	}
	return s
}

func (g *Game) snapshot() stateJSON {
	var b strings.Builder
	for _, p := range g.S.B {
		if p == 0 {
			b.WriteByte('.')
		} else {
			b.WriteByte(p)
		}
	}
	js := stateJSON{
		Board: b.String(), Turn: string(g.S.Turn), Player: string(g.PlayerColor),
		LastFrom: -1, LastTo: -1, CheckSq: -1,
		Over: g.Over, Status: g.Status, Level: g.Level,
		Legal: []string{}, History: []string{},
	}
	if !g.Over && g.S.Turn == g.PlayerColor {
		for _, m := range g.S.LegalMoves() {
			js.Legal = append(js.Legal, moveStr(m))
		}
	}
	for _, h := range g.History {
		js.History = append(js.History, h.San)
		if h.U.Capt != 0 {
			gl := glyph[lower(h.U.Capt)]
			if colorOf(h.U.Capt) == g.PlayerColor {
				js.CapAI += gl
			} else {
				js.CapMe += gl
			}
		}
	}
	if n := len(g.History); n > 0 {
		js.LastFrom = g.History[n-1].M.From
		js.LastTo = g.History[n-1].M.To
	}
	if g.S.InCheck(g.S.Turn) {
		js.CheckSq = g.S.KingSq(g.S.Turn)
	}
	return js
}

func send(w http.ResponseWriter, g *Game) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g.snapshot())
}

func main() {
	porta := flag.Int("porta", 8080, "porta do servidor")
	perft := flag.Bool("perft", false, "roda testes de geração de lances e sai")
	flag.Parse()

	if *perft {
		s := NewState()
		exp := []int{20, 400, 8902, 197281, 4865609}
		for d := 1; d <= 5; d++ {
			got := Perft(s, d)
			ok := "OK"
			if got != exp[d-1] {
				ok = "FALHOU"
			}
			fmt.Printf("perft %d: %d (esperado %d) %s\n", d, got, exp[d-1], ok)
		}
		return
	}

	game.reset(0, 'w')

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	})

	http.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		game.mu.Lock()
		defer game.mu.Unlock()
		send(w, game)
	})

	http.HandleFunc("/api/new", func(w http.ResponseWriter, r *http.Request) {
		game.mu.Lock()
		defer game.mu.Unlock()
		lvl := game.Level
		if v := r.URL.Query().Get("level"); v != "" {
			fmt.Sscanf(v, "%d", &lvl)
			if lvl < 0 {
				lvl = 0
			}
			if lvl > 9 {
				lvl = 9
			}
		}
		color := byte('w')
		if r.URL.Query().Get("color") == "b" {
			color = 'b'
		}
		game.reset(lvl, color)
		send(w, game)
	})

	http.HandleFunc("/api/move", func(w http.ResponseWriter, r *http.Request) {
		game.mu.Lock()
		defer game.mu.Unlock()
		mv := r.URL.Query().Get("m")
		if game.Over || game.S.Turn != game.PlayerColor {
			send(w, game)
			return
		}
		var chosen *Move
		for _, m := range game.S.LegalMoves() {
			if moveStr(m) == mv {
				mm := m
				chosen = &mm
				break
			}
		}
		if chosen == nil {
			send(w, game)
			return
		}
		game.apply(*chosen)
		if !game.checkEnd() {
			game.aiMove()
		}
		send(w, game)
	})

	http.HandleFunc("/api/undo", func(w http.ResponseWriter, r *http.Request) {
		game.mu.Lock()
		defer game.mu.Unlock()
		n := 1
		if game.S.Turn == game.PlayerColor && len(game.History) >= 2 {
			n = 2
		}
		for i := 0; i < n && len(game.History) > 0; i++ {
			h := game.History[len(game.History)-1]
			game.History = game.History[:len(game.History)-1]
			game.Reps[game.posKey()]--
			game.S.Unmake(h.M, h.U)
		}
		game.Over = false
		game.Status = "Lance desfeito. Sua vez."
		if game.S.Turn != game.PlayerColor {
			game.aiMove()
		}
		send(w, game)
	})

	addr := fmt.Sprintf(":%d", *porta)
	fmt.Printf("♟ Salão de Xadrez rodando em http://localhost%s — abra no navegador para jogar.\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		fmt.Println("erro:", err)
	}
}
