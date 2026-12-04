package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	m := transform(read())
	fmt.Printf("m:\n%v", m)
	rez := m.CountSquares()
	fmt.Printf("rez: %v\n", rez)
}

type forestMap struct {
	arr        [][]byte
	xlen, ylen int
}

func (fm *forestMap) CountSquares() int {
	sum := 0

	for y, line := range fm.arr {
		for x := range line {
			if fm.checkSquare(x, y) {
				fmt.Printf("Square found on (x:%d,y:%d)\n", x, y)
				sum++
			}
		}
	}

	return sum
}

func (fm *forestMap) checkSquare(x, y int) bool {
	xstep := fm.xlen - x - 1
	ystep := fm.ylen - y - 1

	fmt.Printf("(x:%d,y:%d)", x, y)
	fmt.Printf("xstep: %v ", xstep)
	fmt.Printf("ystep: %v\n", ystep)

	if xstep == 0 || xstep > ystep {
		return false
	}

	if fm.arr[y][x] != TREE {
		return false
	}
	if fm.arr[y][x+xstep] != TREE {
		return false
	}
	if fm.arr[y+xstep][x] != TREE {
		return false
	}
	if fm.arr[y+xstep][x+xstep] != TREE {
		return false
	}

	return true
}

func (fm *forestMap) String() string {
	b := strings.Builder{}
	for _, line := range fm.arr {
		for _, a := range line {
			b.WriteByte(a)
		}
		b.WriteRune(NEW_LINE)
	}
	return b.String()
}

const (
	NEW_LINE = '\n'
	TREE     = '#'
	GROUND   = '.'
)

func read() []byte {
	file, err := os.Open("./input")
	if err != nil {
		panic("Failed to open file")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		panic("Failed to read file")
	}
	return data
}

func transform(raw []byte) *forestMap {
	arr := make([][]byte, 0, len(raw))

	line := make([]byte, 0)
	for _, b := range raw {
		if b == NEW_LINE {
			arr = append(arr, line)
			line = make([]byte, 0)
		} else {
			line = append(line, b)
		}
	}

	ylen := len(arr)
	xlen := len(arr[0])
	return &forestMap{arr, xlen, ylen}
}

func backIndex[S ~[]E, E comparable](slice S, element E) int {
	for i := len(slice) - 1; i > 0; i-- {
		if slice[i] == element {
			return i
		}
	}
	return -1
}
