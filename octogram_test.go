package main

import "testing"

// canonical returns the smallest of the 8 equivalent orientations.
func canonical(bf BoardField) string {
	var min string
	for i := 0; i < 8; i++ {
		var t BoardField
		for x := range bf {
			for y := range bf[x] {
				if i == 4 {
					t[y][x] = bf[x][y] // mirror
				} else {
					t[y][kBoardWidth-1-x] = bf[x][y] // rotate
				}
			}
		}
		bf = t
		if s := bf.String(); min == "" || s < min {
			min = s
		}
	}
	return min
}

func TestAllSolutions(t *testing.T) {
	pieces := newPieces()
	ch := make(chan *BoardField, 1024)
	go newSolver(pieces, ch).solve(4)
	seen := make(map[string]bool)
	for bf := <-ch; bf != nil; bf = <-ch {
		seen[canonical(*bf)] = true
		// every piece must be there in one of its orientations
		for i := range pieces {
			var field pieceField
			var body positions
			minx, miny := kBoardHeight, kBoardWidth
			for x := range bf {
				for y := range bf[x] {
					if bf[x][y] == pieces[i].id {
						body = append(body, position{x, y})
						if x < minx {
							minx = x
						}
						if y < miny {
							miny = y
						}
					}
				}
			}
			for _, p := range body {
				if p.x-minx >= kPieceMaxSize || p.y-miny >= kPieceMaxSize {
					t.Fatalf("piece %d is torn apart:\n%v", i+1, bf)
				}
				field[p.x-minx][p.y-miny] = 1
			}
			op := newOrientedPiece(field)
			if !pieces[i].matches(&op) {
				t.Fatalf("piece %d has a wrong shape:\n%v", i+1, bf)
			}
		}
	}
	if len(seen) != 16146 {
		t.Errorf("got %d different solutions, want 16146", len(seen))
	}
}
