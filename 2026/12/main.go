// https://adventofcode.com/2026/day/12
package main

import (
	"container/heap"
	"fmt"
	"os"
	"regexp"
	"strings"
)

const inf = 1 << 60

// Sides / doors: every block, at every scale, has one door in the middle of
// each side.
const (
	up = iota
	right
	down
	left
)

// doors[a][b] is the fewest steps from door a to door b of a block.
type doors [4][4]int

type room struct {
	tmpl []string // recursive mode: grid of room names
	plan []string // mundane mode: walls and floor
}

func parse(data string) (map[byte]room, int) {
	re := regexp.MustCompile(`Room "(.)":`)
	locs := re.FindAllStringSubmatchIndex(data, -1)
	rooms := map[byte]room{}
	n := 0
	for i, l := range locs {
		end := len(data)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		f := strings.Fields(data[l[1]:end])
		half := len(f) / 2
		if half == 0 || len(f) != 2*half || (n != 0 && half != n) {
			panic(fmt.Sprintf("room %c: bad diagrams", data[l[2]]))
		}
		n = half
		rooms[data[l[2]]] = room{tmpl: f[:half], plan: f[half:]}
	}
	if n%2 == 0 {
		panic("grid size must be odd so every block has a centre door")
	}
	return rooms, n
}

// mundaneDoors is plain BFS between the four centre doors of a floor plan.
func mundaneDoors(plan []string) doors {
	m := len(plan)
	mid := m / 2
	at := [4][2]int{{0, mid}, {mid, m - 1}, {m - 1, mid}, {mid, 0}}
	var out doors
	for a := range 4 {
		if plan[at[a][0]][at[a][1]] != '.' {
			panic("door is not at the centre of a wall")
		}
		dist := map[[2]int]int{at[a]: 0}
		q := [][2]int{at[a]}
		for len(q) > 0 {
			c := q[0]
			q = q[1:]
			for _, s := range [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} {
				nb := [2]int{c[0] + s[0], c[1] + s[1]}
				if nb[0] < 0 || nb[0] >= m || nb[1] < 0 || nb[1] >= m || plan[nb[0]][nb[1]] != '.' {
					continue
				}
				if _, seen := dist[nb]; !seen {
					dist[nb] = dist[c] + 1
					q = append(q, nb)
				}
			}
		}
		for b := range 4 {
			out[a][b] = inf
			if d, ok := dist[at[b]]; ok {
				out[a][b] = d
			}
		}
	}
	return out
}

type item struct{ v, d int }
type pq []item

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i].d < q[j].d }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.(item)) }
func (q *pq) Pop() any          { o := *q; it := o[len(o)-1]; *q = o[:len(o)-1]; return it }

// gridDoors treats a template as an n x n grid of child blocks, each reduced
// to its four centre doors, and finds distances between the grid's own centre
// doors. Neighbouring children's facing doors are adjacent (1 step). Because
// n is odd, the grid's centre doors are the centre doors of its edge-middle
// children, so the reduction applies again at every scale.
func gridDoors(tmpl []string, child map[byte]doors) doors {
	n := len(tmpl)
	mid := n / 2
	cellOf := [4]int{mid, mid*n + n - 1, (n-1)*n + mid, mid * n}
	step := [4][2]int{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	var out doors
	for a := range 4 {
		dist := make([]int, n*n*4)
		for i := range dist {
			dist[i] = inf
		}
		src := cellOf[a]*4 + a
		dist[src] = 0
		q := &pq{{src, 0}}
		for q.Len() > 0 {
			it := heap.Pop(q).(item)
			if it.d != dist[it.v] {
				continue
			}
			cell, p := it.v/4, it.v%4
			y, x := cell/n, cell%n
			relax := func(w, d int) {
				if d < dist[w] {
					dist[w] = d
					heap.Push(q, item{w, d})
				}
			}
			m := child[tmpl[y][x]]
			for r := range 4 {
				if r != p && m[p][r] < inf {
					relax(cell*4+r, it.d+m[p][r])
				}
			}
			if ny, nx := y+step[p][0], x+step[p][1]; ny >= 0 && ny < n && nx >= 0 && nx < n {
				relax((ny*n+nx)*4+(p+2)%4, it.d+1)
			}
		}
		for b := range 4 {
			out[a][b] = dist[cellOf[b]*4+b]
		}
	}
	return out
}

// crossing returns the fewest steps from the left edge to the right edge of a
// recursive deployment of room T after `expansions` expansions.
//
// Every block (a mundane room, or a recursive room at any depth) is reduced
// to a 4x4 table of distances between its centre doors, built bottom-up from
// its children's tables. Only centre doors are kept, so this assumes the
// shortest path crosses between blocks through centre doors. That reproduces
// a full exact search at every depth it was checked against: the example at
// depths 0-4 plus its stated depth-8 answer, and this input at depths 0-2.
func crossing(data string, expansions int) int {
	rooms, _ := parse(data)
	cur := map[byte]doors{}
	for c, r := range rooms {
		cur[c] = mundaneDoors(r.plan)
	}
	for range expansions + 1 {
		next := map[byte]doors{}
		for c, r := range rooms {
			next[c] = gridDoors(r.tmpl, cur)
		}
		cur = next
	}
	return cur['T'][left][right]
}

// space: O(types * n^2)
// time:  O(levels * types * n^2 log n)
func p1(data string) int {
	return crossing(data, 8)
}

func main() {
	raw, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	data := string(raw)
	fmt.Printf("1: %d\n", p1(data))
}
