package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
)

const NEW_LINE = '\n'

type pair[K any, V any] struct {
	k K
	v V
}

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

func transform(raw []byte) []int {
	arr := make([]int, 0, len(raw))

	buf := make([]byte, 0)
	for _, b := range raw {
		if b == NEW_LINE {
			word := string(buf)
			num, err := strconv.ParseInt(word, 10, 32)
			if err != nil {
				fmt.Printf("Failed to convert number %s, err: %v\n", word, err)
				panic("Failed to convert number")
			}
			arr = append(arr, int(num))

			buf = make([]byte, 0)
			continue
		}
		buf = append(buf, b)
	}

	return arr
}

func sum(data []int) (int, int, int) {
	m := make(map[int]int, len(data))

	for _, n := range data {
		m[n]++
	}

	arr := make([]pair[int, int], 0, len(m))

	for n, c := range m {
		arr = append(arr, pair[int, int]{n, c})
	}
	slices.SortFunc(arr, func(a, b pair[int, int]) int {
		return a.v - b.v
	})

	//fmt.Printf("m: %v\n", m)
	fmt.Printf("arr: %v\n", arr)
	return arr[0].k, arr[1].k, arr[2].k
}

func main() {
	rawdata := read()
	// fmt.Printf("data %+v\n", rawdata)
	data := transform(rawdata)
	// fmt.Printf("data: %v\n", data)
	a, b, c := sum(data)
	var rez uint64 = 1
	rez *= uint64(a)
	rez *= uint64(b)
	rez *= uint64(c)
	fmt.Printf("Rez %d\n", rez)
}
