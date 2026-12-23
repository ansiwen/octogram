package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
)

var stopcount = flag.Int("c", 0, "stop after that many solutions")
var numberofcpus = flag.Int("j", runtime.NumCPU(), "how many CPU cores to be used")

const kPieceMaxSize = 5
const kBoardHeight = 8
const kBoardWidth = 8

type pieceID int
type pieceField [kPieceMaxSize][kPieceMaxSize]pieceID

// list of available pieces
var pieces_init = [...]pieceField{
	{
		{1, 1, 1, 1, 1},
	},
	{
		{1, 1, 1, 1},
		{1},
	},
	{
		{1, 1, 1},
		{1},
		{1},
	},
	{
		{1, 1, 1, 1},
		{0, 1},
	},
	{
		{1, 1},
		{0, 1, 1},
		{0, 1},
	},
	{
		{0, 1},
		{1, 1, 1},
		{0, 1},
	},
	{
		{1, 1, 1},
		{1, 1},
	},
	{
		{1},
		{1, 1, 1},
		{1},
	},
	{
		{0, 1, 1},
		{1, 1},
		{1},
	},
	{
		{1, 1},
		{1},
		{1, 1},
	},
	{
		{0, 1, 1, 1},
		{1, 1},
	},
	{
		{0, 1, 1},
		{0, 1},
		{1, 1},
	},
	{
		{1, 1},
		{1, 1},
	},
}

const kNumberOfPieces = len(pieces_init)

// /////////////////////////////
// position
// /////////////////////////////
type position struct {
	x, y int
}

type positions []position

func (p positions) Len() int {
	return len(p)
}

func (p positions) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p positions) Less(i, j int) bool {
	if p[i].x < p[j].x || (p[i].x == p[j].x && p[i].y < p[j].y) {
		return true
	}
	return false
}

// /////////////////////////////
// orientedPiece
// /////////////////////////////
type orientedPiece struct {
	h, w         int
	body, border positions
}

func (op orientedPiece) String() string {
	var result bytes.Buffer
	f := make([][]rune, op.h+2)
	for i := range f {
		f[i] = make([]rune, op.w+2)
	}
	for _, p := range op.border {
		f[p.x+1][p.y+1] = '○'
	}
	for _, p := range op.body {
		f[p.x+1][p.y+1] = '●'
	}
	result.WriteString("\n")
	for _, l := range f {
		for _, c := range l {
			if c != 0 {
				result.WriteString(fmt.Sprintf("%c ", c))
			} else {
				result.WriteString("  ")
			}
		}
		result.WriteString("\n")
	}
	return result.String()
}

func newOrientedPiece(p pieceField) orientedPiece {
	var op orientedPiece
	body_map := make(map[position]struct{})
	border_map := make(map[position]struct{})
	for i := range p {
		for j := range p[i] {
			if p[i][j] != 0 {
				if i+1 > op.h {
					op.h = i + 1
				}
				if j+1 > op.w {
					op.w = j + 1
				}
				body_map[position{i, j}] = struct{}{}
				border_map[position{i + 1, j}] = struct{}{}
				border_map[position{i - 1, j}] = struct{}{}
				border_map[position{i, j + 1}] = struct{}{}
				border_map[position{i, j - 1}] = struct{}{}
			}
		}
	}
	op.body = make(positions, len(body_map))
	i := 0
	for k := range body_map {
		op.body[i] = k
		i++
	}
	sort.Sort(op.body)
	for k := range border_map {
		_, is_body := body_map[k]
		if !is_body {
			op.border = append(op.border, k)
		}
	}
	sort.Sort(op.border)
	return op
}

func (op *orientedPiece) equals(rhs *orientedPiece) bool {
	if len(op.body) != len(rhs.body) ||
		op.h != rhs.h || op.w != rhs.w {
		return false
	}
	for i := range op.body {
		if op.body[i] != rhs.body[i] {
			return false
		}
	}
	return true
}

func (op *orientedPiece) rotate() orientedPiece {
	var rotated orientedPiece
	rotated.h = op.w
	rotated.w = op.h
	for i := range op.body {
		rotated.body = append(rotated.body, position{x: op.w - 1 - op.body[i].y, y: op.body[i].x})
	}
	sort.Sort(rotated.body)
	for i := range op.border {
		rotated.border = append(rotated.border, position{x: op.w - 1 - op.border[i].y, y: op.border[i].x})
	}
	sort.Sort(rotated.border)
	return rotated
}

func (op *orientedPiece) mirror() orientedPiece {
	var mirrored orientedPiece
	mirrored.h = op.w
	mirrored.w = op.h
	for i := range op.body {
		mirrored.body = append(mirrored.body, position{x: op.body[i].y, y: op.body[i].x})
	}
	sort.Sort(mirrored.body)
	for i := range op.border {
		mirrored.border = append(mirrored.border, position{x: op.border[i].y, y: op.border[i].x})
	}
	sort.Sort(mirrored.border)
	return mirrored
}

// /////////////////////////////
// piece
// /////////////////////////////
type piece struct {
	ops []orientedPiece
	id  pieceID
}

func (p piece) String() string {
	return fmt.Sprintf("id: %v\n%v\n", p.id, p.ops)
}

func newPiece(p pieceField, id pieceID) *piece {
	new_piece := piece{id: id}
	op := newOrientedPiece(p)
	new_piece.ops = append(new_piece.ops, op)
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.mirror()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	op = op.rotate()
	if !new_piece.matches(&op) {
		new_piece.ops = append(new_piece.ops, op)
	}
	return &new_piece
}

func (p *piece) matches(op *orientedPiece) bool {
	for i := range p.ops {
		if p.ops[i].equals(op) {
			return true
		}
	}
	return false
}

// /////////////////////////////
// BoardField
// /////////////////////////////
type BoardField [kBoardHeight][kBoardWidth]pieceID

// String returns the game board as a string.
func (bf *BoardField) String() string {
	var buf bytes.Buffer
	for x := range bf {
		for y := range bf[x] {
			c := "  "
			if bf[x][y] != 0 {
				c = string(bf.getRune(x, y)) + " "
			}
			buf.WriteString(c)
		}
		buf.WriteByte('\n')
	}
	return buf.String()
}

func (bf *BoardField) getRune(x, y int) rune {
	return '🍅' - 1 + rune(bf[x][y])
}

///////////////////////////////
// solver
///////////////////////////////

// The board is a uint64, bit 8*x+y is set if that square is filled. The search
// always fills the first empty square, so a placement can be stored relative to
// that square: bits 0-39 are the squares of the piece, bits 40-52 tell which
// piece it is. One AND then checks for free squares and an unused piece at once.
const kUsedShift = 40
const kSquares = 1<<kUsedShift - 1
const kFull = ^uint64(0)

const kNotFirstColumn = 0xfefefefefefefefe
const kNotLastColumn = 0x7f7f7f7f7f7f7f7f

// The plus is placed up front, so it gets the last bit and the completion sets
// only need the bits of the other pieces.
const kBar = 0
const kPlus = 5
const kPlusBit = kNumberOfPieces - 1
const kVerticalBar = 1<<(kUsedShift+kBar) | 0x101010101

// When all squares before this one are filled, the rest is looked up. Smaller
// values need more memory for the table, but are not faster. Larger values make
// the search slower.
const kCutSquare = 5 * kBoardWidth

// Number of pieces placed before the search is split into tasks.
const kSplitDepth = 4

// The completion table must have more slots than there are reachable boards, or
// complete never ends. With kCutSquare = 40 there are 91077.
const kTableBits = 17

// pieceSets is a set of piece sets: bit n is set if the pieces in the bits of n
// are in it.
type pieceSets [1 << (kNumberOfPieces - 1) / 64]uint64

var noSets = new(pieceSets)

// clearedBit[i] selects the numbers below 64 that have bit i cleared
var clearedBit = [6]uint64{
	0x5555555555555555, 0x3333333333333333, 0x0f0f0f0f0f0f0f0f,
	0x00ff00ff00ff00ff, 0x0000ffff0000ffff, 0x00000000ffffffff,
}

// placements by first empty square and state of the squares next to it
type placements [kBoardHeight * kBoardWidth][64][]uint64

type completion struct {
	board atomic.Uint64
	sets  atomic.Pointer[pieceSets]
}

type solver struct {
	all         placements
	completions []completion
	ch          chan *BoardField
}

// search is a partly filled board
type search struct {
	banned      uint64 // placement that is not allowed
	board, used uint64
	placed      [kNumberOfPieces]uint64
}

// pieceBit swaps the plus with the last piece, and is its own inverse.
func pieceBit(idx int) int {
	switch idx {
	case kPlus:
		return kPlusBit
	case kPlusBit:
		return kPlus
	}
	return idx
}

// neighbourhood returns the state of 6 squares next to the first empty one: 2 to
// the right and 4 in the next row.
func neighbourhood(rel uint64) uint64 {
	return rel>>1&3 | rel>>6&15<<2
}

func newSolver(pieces *[kNumberOfPieces]piece, ch chan *BoardField) *solver {
	s := &solver{ch: ch, completions: make([]completion, 1<<kTableBits)}
	for idx := range pieces {
		for i := range pieces[idx].ops {
			op := &pieces[idx].ops[i]
			for x := 0; x+op.h <= kBoardHeight; x++ {
				for y := 0; y+op.w <= kBoardWidth; y++ {
					var mask uint64
					for _, p := range op.body {
						mask |= 1 << uint((x+p.x)*kBoardWidth+y+p.y)
					}
					first := bits.TrailingZeros64(mask)
					mask >>= uint(first)
					for n := range s.all[first] {
						if neighbourhood(mask)&uint64(n) != 0 {
							continue
						}
						m := mask | 1<<uint(kUsedShift+pieceBit(idx))
						s.all[first][n] = append(s.all[first][n], m)
					}
				}
			}
		}
	}
	s.completions[tableIndex(kFull)].board.Store(kFull)
	s.completions[tableIndex(kFull)].sets.Store(&pieceSets{1})
	return s
}

// hasHole tells if there is a single enclosed empty square.
func hasHole(board uint64) bool {
	free := ^board
	return free&^(free<<8|free>>8|free<<1&kNotFirstColumn|free>>1&kNotLastColumn) != 0
}

func tableIndex(board uint64) uint64 {
	return board * 0x9e3779b97f4a7c15 >> (64 - kTableBits)
}

// complete returns all sets of pieces that can fill the rest of the board. The
// results are shared by all workers. Two of them may compute the same entry at
// the same time, which is harmless, since they get the same result.
func (s *solver) complete(board uint64) *pieceSets {
	i := tableIndex(board)
	for {
		b := s.completions[i].board.Load()
		if b == board {
			if sets := s.completions[i].sets.Load(); sets != nil {
				return sets
			}
			break
		}
		if b == 0 {
			break
		}
		i = (i + 1) % (1 << kTableBits)
	}
	sets := noSets
	first := uint(bits.TrailingZeros64(^board)) % 64
	rel := board >> first & kSquares
	for _, m := range s.all[first][neighbourhood(rel)] {
		b := board | m&kSquares<<first
		if m&(rel|1<<(kUsedShift+kPlusBit)) != 0 || hasHole(b) {
			continue
		}
		rest := s.complete(b)
		if rest == noSets {
			continue
		}
		if sets == noSets {
			sets = new(pieceSets)
		}
		// add this piece to all sets that don't have it yet
		bit := uint(bits.TrailingZeros64(m >> kUsedShift))
		if bit < 6 {
			for j, w := range rest {
				sets[j] |= w & clearedBit[bit] << (1 << bit)
			}
		} else {
			for j, w := range rest {
				if j>>(bit-6)&1 == 0 {
					sets[j|1<<(bit-6)] |= w
				}
			}
		}
	}
	for !s.completions[i].board.CompareAndSwap(0, board) && s.completions[i].board.Load() != board {
		i = (i + 1) % (1 << kTableBits)
	}
	s.completions[i].sets.Store(sets)
	return sets
}

// fill fills the board from the first empty square on. After depth pieces the
// search is handed to split instead, if there is one.
func (s *solver) fill(st *search, board, used uint64, cut uint, depth int, split func(search)) {
	if board == kFull {
		s.ch <- st.boardField()
		return
	}
	if depth == 0 && split != nil {
		task := *st
		task.board, task.used = board, used
		split(task)
		return
	}
	first := uint(bits.TrailingZeros64(^board)) % 64
	if first >= cut {
		unused := ^used >> kUsedShift & (1<<kPlusBit - 1)
		if s.complete(board)[unused/64]>>(unused%64)&1 == 0 {
			return
		}
		// there is a solution, search the rest to get it
		cut = 64
	}
	rel := board >> first & kSquares
	for _, m := range s.all[first][neighbourhood(rel)] {
		if m&(rel|used) != 0 || m == st.banned {
			continue
		}
		mask := m & kSquares << first
		if hasHole(board | mask) {
			continue
		}
		piece := m &^ kSquares
		st.placed[bits.TrailingZeros64(piece>>kUsedShift)%kNumberOfPieces] = mask
		s.fill(st, board|mask, used|piece, cut, depth-1, split)
	}
}

func (st *search) boardField() *BoardField {
	var bf BoardField
	for bit, mask := range st.placed {
		for ; mask != 0; mask &= mask - 1 {
			i := bits.TrailingZeros64(mask)
			bf[i/kBoardWidth][i%kBoardWidth] = pieceID(pieceBit(bit) + 1)
		}
	}
	return &bf
}

// solve sends all solutions to the channel, and nil when it is done.
func (s *solver) solve(workers int) {
	// Every solution has 8 equivalent orientations. They are skipped by keeping
	// the center of the plus in one eighth of the board. On the diagonal two
	// orientations are left, one of them has a horizontal and one a vertical bar.
	// (1,1) is left out, because it encloses the corner.
	var tasks []search
	for _, c := range []position{{1, 2}, {1, 3}, {2, 3}, {2, 2}, {3, 3}} {
		st := search{}
		if c.x == c.y {
			st.banned = kVerticalBar
		}
		center := uint(c.x*kBoardWidth + c.y)
		plus := uint64(1)<<center | 1<<(center-1) | 1<<(center+1) |
			1<<(center-kBoardWidth) | 1<<(center+kBoardWidth)
		st.placed[kPlusBit] = plus
		s.fill(&st, plus, 1<<(kUsedShift+kPlusBit), kCutSquare, kSplitDepth-1, func(t search) {
			tasks = append(tasks, t)
		})
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				n := int(next.Add(1)) - 1
				if n >= len(tasks) {
					return
				}
				t := tasks[n]
				s.fill(&t, t.board, t.used, kCutSquare, 0, nil)
			}
		}()
	}
	wg.Wait()
	s.ch <- nil
}

// /////////////////////////////
// Main
// /////////////////////////////
func newPieces() *[kNumberOfPieces]piece {
	var pieces [kNumberOfPieces]piece
	for i := range pieces_init {
		pieces[i] = *newPiece(pieces_init[i], pieceID(i+1))
	}
	return &pieces
}

func main() {
	flag.Parse()
	runtime.GOMAXPROCS(*numberofcpus)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	pieces := newPieces()
	fmt.Fprintln(out, *pieces)
	ch := make(chan *BoardField, 1024)
	go newSolver(pieces, ch).solve(runtime.GOMAXPROCS(0))
	cnt := 0
	for bf := range ch {
		if bf == nil {
			// all solver terminated
			break
		}
		cnt++
		fmt.Fprintln(out, "Solution ", cnt)
		fmt.Fprintln(out, bf)
		if cnt == *stopcount {
			break
		}
	}
}
