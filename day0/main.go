package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	rawdata := read()
	fmt.Printf("data %+v\n", rawdata)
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
