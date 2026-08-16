package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	reverse := flag.Bool("r", false, "逆序")
	ignoreCase := flag.Bool("ignore-case", false, "忽略大小写")
	unique := flag.Bool("u", false, "去重（相同行只留一个）")
	byLen := flag.Bool("len", false, "按行长度排序")
	numeric := flag.Bool("numeric", false, "按行首数字自然排序")
	flag.Parse()

	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	text := strings.TrimRight(string(data), "\n")
	lines := strings.Split(text, "\n")

	var out []string
	switch {
	case *numeric:
		out = SortNumeric(lines, *reverse)
	case *byLen:
		out = SortByLength(lines, *reverse)
	default:
		out = SortLines(lines, *reverse, *ignoreCase, *unique)
	}

	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for _, l := range out {
		fmt.Fprintln(w, l)
	}
}
