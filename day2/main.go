package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

var (
	opOrder              = []byte("roygbv")
	ErrEndOfInstructions = errors.New("end of instructions")
	sortValues           = map[byte]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
)

func main() {
	fmt.Printf("opOrder[0]: %c\n", opOrder[0])
	rawdata := read()
	iis := transform(rawdata)
	fmt.Printf("data %+v\n", rawdata)
	fmt.Printf("iis: %v\n", iis)
	sum := 0
	f := filed{poss: 'r'}
	for {
		c, err := iis.next()
		if err != nil {
			break
		}
		sum += f.walk(c)
	}
	fmt.Printf("sum: %v\n", sum)
}

const NEW_LINE = '\n'

func read() []byte {
	file, err := os.Open("./input")
	if err != nil {
		panic("Failed to open file")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		panic("Failed to read file")
	}
	return data[:len(data)-1]
}

type inst struct {
	instructions []byte
	index        int
}

func (i *inst) next() (byte, error) {
	if i.index == len(i.instructions) {
		return 0, ErrEndOfInstructions
	}
	current := i.instructions[i.index]
	i.index++
	return current, nil
}

func (i *inst) String() string {
	b := strings.Builder{}
	b.Grow(len(i.instructions) + 2)
	b.WriteRune('[')
	for _, r := range i.instructions {
		b.WriteByte(r)
	}
	b.WriteRune(']')
	return b.String()
}

func transform(raw []byte) *inst {
	slices.SortFunc(raw, func(a, b byte) int {
		return sortValues[b] - sortValues[a]
	})
	i := &inst{instructions: raw}
	return i
}

type filed struct {
	poss byte
}

// walk take a instruction c and walks to it returning a number of steps
func (f *filed) walk(c byte) int {
	fmt.Printf("c: %c\n", c)
	steps := slices.Index(opOrder, c)
	fmt.Printf("steps: %v\n", steps)
	position := slices.Index(opOrder, f.poss)
	fmt.Printf("position: %v\n", position)
	steps = steps - position
	fmt.Printf("steps: %v\n", steps)
	if steps <= 0 {
		steps += 6
	}
	fmt.Printf("steps: %v\n", steps)
	f.poss = c
	return steps
}
