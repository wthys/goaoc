package day9

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2024"
}

func (s solution) Day() string {
	return "9"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	dm, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	sectors := dm.Sectors()
	opts.Debugf("START : %v\n", sectors)

	gapHint := 0 // everything before this index is a file, never a gap
	for {
		firstGapIndex := -1
		for idx := gapHint; idx < len(sectors); idx++ {
			if sectors[idx].id < 0 {
				firstGapIndex = idx
				break
			}
		}
		if firstGapIndex < 0 {
			break
		}
		gapHint = firstGapIndex

		// trailing entries are gaps (merged by Compact), so this is O(1)
		lastSectorIndex := len(sectors)
		for idx := len(sectors) - 1; idx >= 0; idx-- {
			if sectors[idx].id >= 0 {
				lastSectorIndex = idx
				break
			}
		}

		opts.Debugf("DURING: %v\n", sectors)

		if firstGapIndex > lastSectorIndex {
			break
		}

		sectors = sectors.ExchangeAt(firstGapIndex, lastSectorIndex)
	}

	opts.Debugf("AFTER : %v\n", sectors)

	return solver.Solved(sectors.Checksum())
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	dm, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	sectors := dm.Sectors()
	maxID := (len(dm)+1)/2 - 1
	hi := len(sectors) - 1 // upper bound for where the next file can be

	for id := maxID; id >= 0; id-- {
		hi = min(hi, len(sectors)-1)

		lastFileIndex := hi
		for sectors[lastFileIndex].id != id {
			lastFileIndex--
		}
		hi = lastFileIndex // a split to the left shifts the next file by at most +1, never past this

		fileToMove := sectors[lastFileIndex]
		opts.Debugf("COMPACTING %v : %v\n", fileToMove.id, sectors)

		firstSuitableGapIndex := -1
		for idx := 0; idx < lastFileIndex; idx++ {
			if sectors[idx].id < 0 && sectors[idx].length >= fileToMove.length {
				firstSuitableGapIndex = idx
				break
			}
		}
		if firstSuitableGapIndex < 0 {
			continue
		}

		sectors = sectors.ExchangeAt(firstSuitableGapIndex, lastFileIndex)
	}

	return solver.Solved(sectors.Checksum())
}

type (
	DiskMap []int
	Sectors []Sector
	Sector  struct {
		length int
		id     int
	}
)

func sector(id, length int) Sector {
	return Sector{length, id}
}

func (dm DiskMap) Sectors() Sectors {
	sectors := Sectors{}
	id := 0
	for idx, n := range dm {
		if idx%2 == 0 {
			sectors = append(sectors, Sector{n, id})
			id += 1
		} else {
			sectors = append(sectors, Sector{n, -1})
		}
	}
	return sectors
}

func (sectors Sectors) DiskMap() DiskMap {
	dm := DiskMap{}
	lastId := -1
	for _, sector := range sectors {
		if lastId >= 0 && sector.id >= 0 {
			dm = append(dm, 0)
		}
		dm = append(dm, sector.length)
		lastId = sector.id
	}
	return dm
}

func (sectors Sectors) String() string {
	str := ""
	alfa := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNPQRSTUVWXYZ"
	for _, sector := range sectors {
		if sector.id >= 0 {
			str += strings.Repeat(string(alfa[sector.id%len(alfa)]), sector.length)
		} else {
			str += strings.Repeat(".", sector.length)
		}
	}
	return str
}

func (sectors Sectors) Compact() Sectors {
	if len(sectors) <= 1 {
		return sectors
	}

	compacted := make(Sectors, 0, len(sectors))
	newSector := sectors[0]
	lastId := newSector.id
	for _, sector := range sectors[1:] {
		if sector.id == lastId {
			newSector.length += sector.length
		} else {
			compacted = append(compacted, newSector)
			newSector = sector
			lastId = newSector.id
		}
	}

	return append(compacted, newSector)
}

func (sectors Sectors) Checksum() int {
	index := 0
	total := 0
	for _, sector := range sectors {
		n := sector.length
		if sector.id >= 0 {
			idx := index
			sectorSum := 0
			for idx < index+sector.length {
				sectorSum += sector.id * idx
				idx += 1
			}
			total += sectorSum
		}
		index += n
	}
	return total
}

func (left Sector) Exchange(right Sector) ([]Sector, []Sector) {
	if left.id >= 0 || right.id < 0 {
		return []Sector{left}, []Sector{right}
	}

	if left.length == right.length {
		return []Sector{
			sector(right.id, right.length),
		}, []Sector{
			sector(left.id, left.length),
		}
	}

	if left.length > right.length {
		return []Sector{
			sector(right.id, right.length),
			sector(left.id, left.length-right.length),
		}, []Sector{
			sector(-1, right.length),
		}
	}

	return []Sector{
		sector(right.id, left.length),
	}, []Sector{
		sector(right.id, right.length-left.length),
		sector(-1, left.length),
	}
}

// mergeAt merges sectors[i] into sectors[i-1] when both have the same id.
func (sectors Sectors) mergeAt(i int) Sectors {
	if i <= 0 || i >= len(sectors) || sectors[i].id != sectors[i-1].id {
		return sectors
	}
	sectors[i-1].length += sectors[i].length
	return slices.Delete(sectors, i, i+1)
}

// ExchangeAt exchanges the gap at gi with the file at fi (gi < fi) in place,
// then merges only the boundaries the exchange can have made adjacent.
func (sectors Sectors) ExchangeAt(gi, fi int) Sectors {
	left, right := sectors[gi].Exchange(sectors[fi])
	sectors = slices.Replace(sectors, fi, fi+1, right...)
	sectors = slices.Replace(sectors, gi, gi+1, left...)

	rs := fi + len(left) - 1                   // start of the right block after the left edit
	sectors = sectors.mergeAt(rs + len(right)) // highest index first,
	sectors = sectors.mergeAt(rs)              // so lower indices stay valid
	sectors = sectors.mergeAt(gi + len(left))
	return sectors.mergeAt(gi)
}

func parseInput(input []string) (DiskMap, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("no disk map found")
	}

	values, _ := util.StringsToInts(util.ExtractRegex("[0-9]", input[0]))
	if len(values) == 0 {
		return nil, fmt.Errorf("no disk map found")
	}
	return DiskMap(values), nil
}
