package main

import (
	"math/rand"
	"strings"
)

// ============ REPRESENTAÇÃO ============
// Tabuleiro: array de 64 bytes. Índice 0 = a8. Brancas maiúsculas, 0 = vazio.

type State struct {
	B      [64]byte
	Turn   byte // 'w' ou 'b'
	Castle [4]bool // K, Q, k, q
	Ep     int
	Half   int
	Full   int
}

type Move struct {
	From, To int
	Promo    byte // 'q','r','b','n' ou 0
	Ep, Dbl  bool
	Castle   byte // 'K', 'Q' ou 0
}

type Undo struct {
	Capt   byte
	CaptSq int
	Castle [4]bool
	Ep     int
	Half   int
	Full   int
	Piece  byte
}

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR"

var files = "abcdefgh"

func NewState() *State {
	s := &State{Turn: 'w', Castle: [4]bool{true, true, true, true}, Ep: -1, Full: 1}
	i := 0
	for _, row := range strings.Split(startFEN, "/") {
		for _, ch := range row {
			if ch >= '1' && ch <= '8' {
				i += int(ch - '0')
			} else {
				s.B[i] = byte(ch)
				i++
			}
		}
	}
	return s
}

func isWhite(p byte) bool { return p >= 'A' && p <= 'Z' }
func colorOf(p byte) byte {
	if p == 0 {
		return 0
	}
	if isWhite(p) {
		return 'w'
	}
	return 'b'
}
func lower(p byte) byte {
	if isWhite(p) {
		return p + 32
	}
	return p
}
func sqName(i int) string {
	return string(files[i&7]) + string(byte('8'-i>>3))
}

var knightD = [8][2]int{{-2, -1}, {-2, 1}, {-1, -2}, {-1, 2}, {1, -2}, {1, 2}, {2, -1}, {2, 1}}
var kingD = [8][2]int{{-1, -1}, {-1, 0}, {-1, 1}, {0, -1}, {0, 1}, {1, -1}, {1, 0}, {1, 1}}
var diagD = [4][2]int{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
var orthD = [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

// Attacked: a cor 'by' ataca a casa sq?
func (s *State) Attacked(sq int, by byte) bool {
	r, c := sq>>3, sq&7
	up := -1
	if by == 'w' {
		up = 1 // peão branco ataca vindo de uma linha abaixo (índice maior)
	}
	for _, dc := range []int{-1, 1} {
		rr, cc := r+up, c+dc
		if rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
			p := s.B[rr*8+cc]
			if p != 0 && colorOf(p) == by && lower(p) == 'p' {
				return true
			}
		}
	}
	for _, d := range knightD {
		rr, cc := r+d[0], c+d[1]
		if rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
			p := s.B[rr*8+cc]
			if p != 0 && colorOf(p) == by && lower(p) == 'n' {
				return true
			}
		}
	}
	for _, d := range kingD {
		rr, cc := r+d[0], c+d[1]
		if rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
			p := s.B[rr*8+cc]
			if p != 0 && colorOf(p) == by && lower(p) == 'k' {
				return true
			}
		}
	}
	for _, d := range diagD {
		rr, cc := r+d[0], c+d[1]
		for rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
			p := s.B[rr*8+cc]
			if p != 0 {
				if colorOf(p) == by && (lower(p) == 'b' || lower(p) == 'q') {
					return true
				}
				break
			}
			rr += d[0]
			cc += d[1]
		}
	}
	for _, d := range orthD {
		rr, cc := r+d[0], c+d[1]
		for rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
			p := s.B[rr*8+cc]
			if p != 0 {
				if colorOf(p) == by && (lower(p) == 'r' || lower(p) == 'q') {
					return true
				}
				break
			}
			rr += d[0]
			cc += d[1]
		}
	}
	return false
}

func (s *State) KingSq(col byte) int {
	k := byte('k')
	if col == 'w' {
		k = 'K'
	}
	for i := 0; i < 64; i++ {
		if s.B[i] == k {
			return i
		}
	}
	return -1
}

func (s *State) InCheck(col byte) bool {
	opp := byte('w')
	if col == 'w' {
		opp = 'b'
	}
	return s.Attacked(s.KingSq(col), opp)
}

func (s *State) PseudoMoves(capturesOnly bool, out []Move) []Move {
	me := s.Turn
	opp := byte('w')
	if me == 'w' {
		opp = 'b'
	}
	for i := 0; i < 64; i++ {
		p := s.B[i]
		if p == 0 || colorOf(p) != me {
			continue
		}
		r, c := i>>3, i&7
		low := lower(p)
		switch low {
		case 'p':
			dir, startR, promoR := 1, 1, 7
			if me == 'w' {
				dir, startR, promoR = -1, 6, 0
			}
			fwd := (r+dir)*8 + c
			if !capturesOnly && r+dir >= 0 && r+dir < 8 && s.B[fwd] == 0 {
				if r+dir == promoR {
					for _, pr := range []byte{'q', 'r', 'b', 'n'} {
						out = append(out, Move{From: i, To: fwd, Promo: pr})
					}
				} else {
					out = append(out, Move{From: i, To: fwd})
					if r == startR && s.B[(r+2*dir)*8+c] == 0 {
						out = append(out, Move{From: i, To: (r + 2*dir) * 8 + c, Dbl: true})
					}
				}
			}
			for _, dc := range []int{-1, 1} {
				rr, cc := r+dir, c+dc
				if rr < 0 || rr > 7 || cc < 0 || cc > 7 {
					continue
				}
				t := rr*8 + cc
				tp := s.B[t]
				if tp != 0 && colorOf(tp) == opp {
					if rr == promoR {
						for _, pr := range []byte{'q', 'r', 'b', 'n'} {
							out = append(out, Move{From: i, To: t, Promo: pr})
						}
					} else {
						out = append(out, Move{From: i, To: t})
					}
				} else if t == s.Ep && tp == 0 {
					out = append(out, Move{From: i, To: t, Ep: true})
				}
			}
		case 'n':
			for _, d := range knightD {
				rr, cc := r+d[0], c+d[1]
				if rr < 0 || rr > 7 || cc < 0 || cc > 7 {
					continue
				}
				t := rr*8 + cc
				tp := s.B[t]
				if tp == 0 {
					if !capturesOnly {
						out = append(out, Move{From: i, To: t})
					}
				} else if colorOf(tp) == opp {
					out = append(out, Move{From: i, To: t})
				}
			}
		case 'k':
			for _, d := range kingD {
				rr, cc := r+d[0], c+d[1]
				if rr < 0 || rr > 7 || cc < 0 || cc > 7 {
					continue
				}
				t := rr*8 + cc
				tp := s.B[t]
				if tp == 0 {
					if !capturesOnly {
						out = append(out, Move{From: i, To: t})
					}
				} else if colorOf(tp) == opp {
					out = append(out, Move{From: i, To: t})
				}
			}
			if !capturesOnly {
				home := 4
				rookCh := byte('r')
				ksIdx, qsIdx := 2, 3
				if me == 'w' {
					home = 60
					rookCh = 'R'
					ksIdx, qsIdx = 0, 1
				}
				if i == home && !s.InCheck(me) {
					if s.Castle[ksIdx] && s.B[home+1] == 0 && s.B[home+2] == 0 &&
						s.B[home+3] == rookCh &&
						!s.Attacked(home+1, opp) && !s.Attacked(home+2, opp) {
						out = append(out, Move{From: i, To: home + 2, Castle: 'K'})
					}
					if s.Castle[qsIdx] && s.B[home-1] == 0 && s.B[home-2] == 0 && s.B[home-3] == 0 &&
						s.B[home-4] == rookCh &&
						!s.Attacked(home-1, opp) && !s.Attacked(home-2, opp) {
						out = append(out, Move{From: i, To: home - 2, Castle: 'Q'})
					}
				}
			}
		default: // deslizantes
			var dirs [][2]int
			switch low {
			case 'b':
				dirs = diagD[:]
			case 'r':
				dirs = orthD[:]
			case 'q':
				dirs = append(append([][2]int{}, diagD[:]...), orthD[:]...)
			}
			for _, d := range dirs {
				rr, cc := r+d[0], c+d[1]
				for rr >= 0 && rr < 8 && cc >= 0 && cc < 8 {
					t := rr*8 + cc
					tp := s.B[t]
					if tp == 0 {
						if !capturesOnly {
							out = append(out, Move{From: i, To: t})
						}
					} else {
						if colorOf(tp) == opp {
							out = append(out, Move{From: i, To: t})
						}
						break
					}
					rr += d[0]
					cc += d[1]
				}
			}
		}
	}
	return out
}

func (s *State) Make(m Move) Undo {
	u := Undo{Capt: s.B[m.To], CaptSq: m.To, Castle: s.Castle, Ep: s.Ep, Half: s.Half, Full: s.Full, Piece: s.B[m.From]}
	me := s.Turn
	p := s.B[m.From]
	if m.Promo != 0 {
		if me == 'w' {
			s.B[m.To] = m.Promo - 32 // maiúscula
		} else {
			s.B[m.To] = m.Promo
		}
	} else {
		s.B[m.To] = p
	}
	s.B[m.From] = 0
	if m.Ep {
		capSq := m.To + 8
		if me == 'b' {
			capSq = m.To - 8
		}
		u.Capt = s.B[capSq]
		u.CaptSq = capSq
		s.B[capSq] = 0
	}
	if m.Castle != 0 {
		home := 4
		if me == 'w' {
			home = 60
		}
		if m.Castle == 'K' {
			s.B[home+1] = s.B[home+3]
			s.B[home+3] = 0
		} else {
			s.B[home-1] = s.B[home-4]
			s.B[home-4] = 0
		}
	}
	if p == 'K' {
		s.Castle[0], s.Castle[1] = false, false
	}
	if p == 'k' {
		s.Castle[2], s.Castle[3] = false, false
	}
	for _, sq := range [2]int{m.From, m.To} {
		switch sq {
		case 63:
			s.Castle[0] = false
		case 56:
			s.Castle[1] = false
		case 7:
			s.Castle[2] = false
		case 0:
			s.Castle[3] = false
		}
	}
	s.Ep = -1
	if m.Dbl {
		s.Ep = (m.From + m.To) / 2
	}
	if lower(p) == 'p' || u.Capt != 0 {
		s.Half = 0
	} else {
		s.Half++
	}
	if me == 'b' {
		s.Full++
		s.Turn = 'w'
	} else {
		s.Turn = 'b'
	}
	return u
}

func (s *State) Unmake(m Move, u Undo) {
	if s.Turn == 'w' {
		s.Turn = 'b'
	} else {
		s.Turn = 'w'
	}
	me := s.Turn
	s.B[m.From] = u.Piece
	s.B[m.To] = 0
	if u.Capt != 0 {
		s.B[u.CaptSq] = u.Capt
	}
	if m.Castle != 0 {
		home := 4
		if me == 'w' {
			home = 60
		}
		if m.Castle == 'K' {
			s.B[home+3] = s.B[home+1]
			s.B[home+1] = 0
		} else {
			s.B[home-4] = s.B[home-1]
			s.B[home-1] = 0
		}
	}
	s.Castle = u.Castle
	s.Ep = u.Ep
	s.Half = u.Half
	s.Full = u.Full
}

func (s *State) LegalMoves() []Move {
	pseudo := s.PseudoMoves(false, make([]Move, 0, 48))
	out := make([]Move, 0, len(pseudo))
	me := s.Turn
	for _, m := range pseudo {
		u := s.Make(m)
		if !s.InCheck(me) {
			out = append(out, m)
		}
		s.Unmake(m, u)
	}
	return out
}

// ============ AVALIAÇÃO ============

var pieceVal = map[byte]int{'p': 100, 'n': 320, 'b': 330, 'r': 500, 'q': 900, 'k': 0}

var pst = map[byte][64]int{
	'p': {0, 0, 0, 0, 0, 0, 0, 0, 50, 50, 50, 50, 50, 50, 50, 50, 10, 10, 20, 30, 30, 20, 10, 10,
		5, 5, 10, 25, 25, 10, 5, 5, 0, 0, 0, 20, 20, 0, 0, 0, 5, -5, -10, 0, 0, -10, -5, 5,
		5, 10, 10, -20, -20, 10, 10, 5, 0, 0, 0, 0, 0, 0, 0, 0},
	'n': {-50, -40, -30, -30, -30, -30, -40, -50, -40, -20, 0, 0, 0, 0, -20, -40,
		-30, 0, 10, 15, 15, 10, 0, -30, -30, 5, 15, 20, 20, 15, 5, -30,
		-30, 0, 15, 20, 20, 15, 0, -30, -30, 5, 10, 15, 15, 10, 5, -30,
		-40, -20, 0, 5, 5, 0, -20, -40, -50, -40, -30, -30, -30, -30, -40, -50},
	'b': {-20, -10, -10, -10, -10, -10, -10, -20, -10, 0, 0, 0, 0, 0, 0, -10,
		-10, 0, 5, 10, 10, 5, 0, -10, -10, 5, 5, 10, 10, 5, 5, -10,
		-10, 0, 10, 10, 10, 10, 0, -10, -10, 10, 10, 10, 10, 10, 10, -10,
		-10, 5, 0, 0, 0, 0, 5, -10, -20, -10, -10, -10, -10, -10, -10, -20},
	'r': {0, 0, 0, 0, 0, 0, 0, 0, 5, 10, 10, 10, 10, 10, 10, 5, -5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5, -5, 0, 0, 0, 0, 0, 0, -5, -5, 0, 0, 0, 0, 0, 0, -5,
		-5, 0, 0, 0, 0, 0, 0, -5, 0, 0, 0, 5, 5, 0, 0, 0},
	'q': {-20, -10, -10, -5, -5, -10, -10, -20, -10, 0, 0, 0, 0, 0, 0, -10,
		-10, 0, 5, 5, 5, 5, 0, -10, -5, 0, 5, 5, 5, 5, 0, -5, 0, 0, 5, 5, 5, 5, 0, -5,
		-10, 5, 5, 5, 5, 5, 0, -10, -10, 0, 5, 0, 0, 0, 0, -10, -20, -10, -10, -5, -5, -10, -10, -20},
	'k': {-30, -40, -40, -50, -50, -40, -40, -30, -30, -40, -40, -50, -50, -40, -40, -30,
		-30, -40, -40, -50, -50, -40, -40, -30, -30, -40, -40, -50, -50, -40, -40, -30,
		-20, -30, -30, -40, -40, -30, -30, -20, -10, -20, -20, -20, -20, -20, -20, -10,
		20, 20, 0, 0, 0, 0, 20, 20, 20, 30, 10, 0, 0, 10, 30, 20},
}

// Evaluate: positivo = melhor para as brancas
func (s *State) Evaluate() int {
	sc := 0
	for i := 0; i < 64; i++ {
		p := s.B[i]
		if p == 0 {
			continue
		}
		low := lower(p)
		t := pst[low]
		if isWhite(p) {
			sc += pieceVal[low] + t[i]
		} else {
			sc -= pieceVal[low] + t[i^56]
		}
	}
	return sc
}

// ============ BUSCA ============

const mateScore = 100000

func orderMoves(s *State, ms []Move) {
	scores := make([]int, len(ms))
	for i, m := range ms {
		sc := 0
		if v := s.B[m.To]; v != 0 {
			sc += 10*pieceVal[lower(v)] - pieceVal[lower(s.B[m.From])]
		}
		if m.Promo != 0 {
			sc += 9000
		}
		if m.Ep {
			sc += 900
		}
		scores[i] = sc
	}
	// insertion sort decrescente com pontuações em cache
	for i := 1; i < len(ms); i++ {
		m, sc := ms[i], scores[i]
		j := i - 1
		for j >= 0 && scores[j] < sc {
			ms[j+1], scores[j+1] = ms[j], scores[j]
			j--
		}
		ms[j+1], scores[j+1] = m, sc
	}
}

func quiesce(s *State, alpha, beta, sign int) int {
	stand := sign * s.Evaluate()
	if stand >= beta {
		return beta
	}
	if stand > alpha {
		alpha = stand
	}
	caps := s.PseudoMoves(true, make([]Move, 0, 16))
	orderMoves(s, caps)
	me := s.Turn
	for _, m := range caps {
		u := s.Make(m)
		if s.InCheck(me) {
			s.Unmake(m, u)
			continue
		}
		sc := -quiesce(s, -beta, -alpha, -sign)
		s.Unmake(m, u)
		if sc >= beta {
			return beta
		}
		if sc > alpha {
			alpha = sc
		}
	}
	return alpha
}

func alphabeta(s *State, depth, alpha, beta, sign, ply int, useQ bool) int {
	if depth == 0 {
		if useQ {
			return quiesce(s, alpha, beta, sign)
		}
		return sign * s.Evaluate()
	}
	me := s.Turn
	any := false
	ms := s.PseudoMoves(false, make([]Move, 0, 48))
	orderMoves(s, ms)
	for _, m := range ms {
		u := s.Make(m)
		if s.InCheck(me) {
			s.Unmake(m, u)
			continue
		}
		any = true
		sc := -alphabeta(s, depth-1, -beta, -alpha, -sign, ply+1, useQ)
		s.Unmake(m, u)
		if sc >= beta {
			return beta
		}
		if sc > alpha {
			alpha = sc
		}
	}
	if !any {
		if s.InCheck(me) {
			return -mateScore + ply
		}
		return 0
	}
	return alpha
}

// ============ NÍVEIS ============

type Level struct {
	Name  string
	Elo   string
	Depth int
	Noise int
	Quiet bool
	Rnd   float64
}

var Levels = []Level{
	{"Curioso", "~400", 1, 300, false, 0.45},
	{"Iniciante", "~600", 1, 120, false, 0.15},
	{"Casual", "~800", 2, 150, false, 0},
	{"De clube", "~1000", 2, 60, false, 0},
	{"Competidor", "~1200", 3, 90, false, 0},
	{"Estrategista", "~1400", 3, 30, false, 0},
	{"Candidato", "~1600", 4, 0, true, 0},
	{"Especialista", "~1800", 5, 30, true, 0},
	{"Mestre", "~2000", 5, 0, true, 0},
	{"Grão-Mestre", "2200+", 6, 0, true, 0},
}

func AIBestMove(s *State, lvl int) (Move, bool) {
	cfg := Levels[lvl]
	legal := s.LegalMoves()
	if len(legal) == 0 {
		return Move{}, false
	}
	if cfg.Rnd > 0 && rand.Float64() < cfg.Rnd {
		return legal[rand.Intn(len(legal))], true
	}
	sign := -1
	if s.Turn == 'w' {
		sign = 1
	}
	orderMoves(s, legal)
	best := legal[0]
	bestScore := -1 << 30
	for _, m := range legal {
		u := s.Make(m)
		sc := -alphabeta(s, cfg.Depth-1, -1<<30, 1<<30, -sign, 1, cfg.Quiet)
		s.Unmake(m, u)
		if cfg.Noise > 0 {
			sc += int((rand.Float64()*2 - 1) * float64(cfg.Noise))
		}
		if sc > bestScore {
			bestScore = sc
			best = m
		}
	}
	return best, true
}

// ============ NOTAÇÃO (SAN em português) ============

var ptLetter = map[byte]string{'k': "R", 'q': "D", 'r': "T", 'b': "B", 'n': "C"}

func SAN(s *State, m Move, legal []Move) string {
	p := s.B[m.From]
	low := lower(p)
	var b strings.Builder
	switch {
	case m.Castle == 'K':
		b.WriteString("O-O")
	case m.Castle == 'Q':
		b.WriteString("O-O-O")
	case low == 'p':
		if s.B[m.To] != 0 || m.Ep {
			b.WriteByte(files[m.From&7])
			b.WriteByte('x')
		}
		b.WriteString(sqName(m.To))
		if m.Promo != 0 {
			b.WriteByte('=')
			b.WriteString(ptLetter[m.Promo])
		}
	default:
		b.WriteString(ptLetter[low])
		sameFile, sameRank, amb := false, false, false
		for _, o := range legal {
			if o.From != m.From && o.To == m.To && s.B[o.From] == p {
				amb = true
				if o.From&7 == m.From&7 {
					sameFile = true
				}
				if o.From>>3 == m.From>>3 {
					sameRank = true
				}
			}
		}
		if amb {
			if !sameFile {
				b.WriteByte(files[m.From&7])
			} else if !sameRank {
				b.WriteByte(byte('8' - m.From>>3))
			} else {
				b.WriteString(sqName(m.From))
			}
		}
		if s.B[m.To] != 0 {
			b.WriteByte('x')
		}
		b.WriteString(sqName(m.To))
	}
	u := s.Make(m)
	checked := s.InCheck(s.Turn)
	hasMoves := len(s.LegalMoves()) > 0
	s.Unmake(m, u)
	if checked {
		if hasMoves {
			b.WriteByte('+')
		} else {
			b.WriteByte('#')
		}
	}
	return b.String()
}

// Perft para testes de correção
func Perft(s *State, d int) int {
	if d == 0 {
		return 1
	}
	n := 0
	for _, m := range s.LegalMoves() {
		u := s.Make(m)
		n += Perft(s, d-1)
		s.Unmake(m, u)
	}
	return n
}
