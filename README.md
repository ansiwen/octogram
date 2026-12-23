# octogram
#### Fast solver of the octogram puzzle from New Zealand

A friend of mine lent me a puzzle he once bought in New Zealand. Its called Octogram Puzzle, and a very similar puzzle is known as Draught Puzzle. Its goal is to put a number of differently shaped pieces into a square board, while the boards size is 8×8 squares and the pieces are variants of connected squares.

It takes quite some time to find a solution, and I was so annoyed that you just have to try around and almost can’t solve it in a systematic way, that I started to think about how you could efficiently find all possible solutions of the puzzle with a computer algorithm.

The key to a fast algorithm seems to be to detect „dead ends“ of the search path tree as early as possible, that is, partly filled boards that don’t lead to any solution, so that you can skip large amounts of search paths. A typical case are small enclosures (for instance a single square), that none of the left pieces fit into.

The board is stored as a 64 bit integer, one bit per square. The search always fills the first empty square (row by row) with each of the unused pieces in each orientation, and goes back if there is no piece that fits, or if a placement encloses a single empty square. The placements are prepared in advance for every square, so that one AND operation tells if all squares are free and the piece is unused.

Since every solution exists in 8 equivalent orientations (4 rotations x 2 transpositions), the plus-shaped piece is placed first, and only with its center in one eighth of the board. If the center is on the diagonal, two equivalent orientations are left, and only the one with a horizontal bar piece is searched.

When the first five rows of the board are filled, the same remaining shapes show up again and again. So for each of them all sets of pieces that can fill it are calculated only once and kept in a table. The search only continues if the unused pieces are in that table.

The search is split into many small tasks, that are distributed to all CPU cores (see -j option).

My first single-threaded C++ implementation, that used a queue of border squares, found all possible solutions (16146) in 22 minutes on a 2.6 GHz CPU, compiled with g++ 4.4.3 and -O3.

The same algorithm in Go needed 2 minutes on a 4 core system (8 minutes of CPU time). The current version finds all solutions in less than 0.2 seconds on the same system, with about 30 MB of memory.

I am very interested in even faster algorithms or hints how I can further improve my algorithm, so please comment!

<a rel="license" href="http://creativecommons.org/licenses/by-nc-sa/4.0/"><img alt="Creative Commons License" style="border-width:0" src="https://i.creativecommons.org/l/by-nc-sa/4.0/88x31.png" /></a><br />This work is licensed under a <a rel="license" href="http://creativecommons.org/licenses/by-nc-sa/4.0/">Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International License</a>.
