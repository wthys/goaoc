package day15

import (
	"github.com/wthys/goaoc/collections/set"
	"github.com/wthys/goaoc/grid"
	"github.com/wthys/goaoc/solver"

	L "github.com/wthys/goaoc/location"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2024"
}

func (s solution) Day() string {
	return "15"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	warehouse, robot, instructions := readInput(input)

	walls := set.NewFromSlice(warehouse.walls)
	boxes := set.NewFromSlice(warehouse.boxes)

	opts.Debugf("#boxes = %v\n", boxes.Len())

	opts.IfDebugDo(func(_ solver.Options) {
		printWarehouse(walls, boxes, robot)
	})

	for idx, instr := range instructions {
		nrobot := move(instr, robot)
		if walls.Has(nrobot) {
			continue
		}

		if boxes.Has(nrobot) {
			end := nrobot
			for boxes.Has(end) {
				end = move(instr, end)
			}
			if walls.Has(end) {
				continue
			}
			boxes.Remove(nrobot).Add(end)
		}
		robot = nrobot

		opts.Debugf("\n== #%v : %v ==\n", idx, string(instr))
		opts.IfDebugDo(func(_ solver.Options) {
			printWarehouse(walls, boxes, robot)
		})
	}

	opts.Debugf("#boxes = %v\n", boxes.Len())

	total := 0
	boxes.ForEach(func(pos L.Location) {
		total += pos.Y*100 + pos.X
	})

	return solver.Solved(total)
}

func printWarehouse(walls *set.Set[L.Location], boxes *set.Set[L.Location], robot L.Location) {
	g := grid.WithDefault(".")
	walls.ForEach(func(w L.Location) {
		g.Set(w, "#")
	})
	boxes.ForEach(func(b L.Location) {
		g.Set(b, "O")
	})
	g.Set(robot, "@")

	g.Print()
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	warehouse, robot, instructions := readInput(input)

	// widen everything except the robot
	robot = L.New(robot.X*2, robot.Y)

	wallList := L.Locations{}
	for _, w := range warehouse.walls {
		wallList = append(wallList, L.New(w.X*2, w.Y), L.New(w.X*2+1, w.Y))
	}
	boxList := L.Locations{}
	for _, b := range warehouse.boxes {
		boxList = append(boxList, L.New(b.X*2, b.Y)) // left half only
	}

	walls := set.NewFromSlice(wallList)
	boxes := set.NewFromSlice(boxList)

	for _, instr := range instructions {
		d := DIRS[instr]
		nrobot := move(instr, robot)

		// collect every box (by left half) that has to move
		toMove := L.Locations{}
		seen := map[L.Location]bool{}
		frontier := []L.Location{nrobot}
		blocked := false

		for len(frontier) > 0 {
			p := frontier[0]
			frontier = frontier[1:]

			if walls.Has(p) {
				blocked = true
				break
			}

			var left L.Location
			switch {
			case boxes.Has(p):
				left = p
			case boxes.Has(L.New(p.X-1, p.Y)):
				left = L.New(p.X-1, p.Y)
			default:
				continue // empty cell
			}

			if seen[left] {
				continue
			}
			seen[left] = true
			toMove = append(toMove, left)

			right := L.New(left.X+1, left.Y)
			frontier = append(frontier, left.Add(d), right.Add(d))
		}

		if blocked {
			continue
		}

		for _, b := range toMove {
			boxes.Remove(b)
		}
		for _, b := range toMove {
			boxes.Add(b.Add(d))
		}
		robot = nrobot
	}

	total := 0
	boxes.ForEach(func(pos L.Location) {
		total += pos.Y*100 + pos.X
	})

	return solver.Solved(total)
}

type (
	Warehouse struct {
		walls L.Locations
		boxes L.Locations
	}
)

var (
	DIRS = map[rune]L.Location{
		'^': L.New(0, -1),
		'v': L.New(0, 1),
		'<': L.New(-1, 0),
		'>': L.New(1, 0),
	}
)

func move(instr rune, pos L.Location) L.Location {
	return pos.Add(DIRS[instr])
}

func readInput(input []string) (Warehouse, L.Location, string) {
	walls := L.Locations{}
	boxes := L.Locations{}
	robot := L.New(-1, -1)
	instructions := ""

	done := false
	for y, line := range input {
		if len(line) == 0 {
			done = true
			continue
		}

		if done && y > 0 {
			instructions += line
			continue
		}

		if !done {
			for x, p := range line {
				pos := L.New(x, y)
				switch p {
				case '#':
					walls = append(walls, pos)
				case '@':
					robot = pos
				case 'O':
					boxes = append(boxes, pos)
				}
			}
		}
	}

	return Warehouse{walls, boxes}, robot, instructions
}
