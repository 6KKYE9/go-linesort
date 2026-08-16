package main

import (
	"sort"
	"strings"
)

// SortLines 按字典序排序，可选逆序。
func SortLines(lines []string, reverse, ignoreCase, unique bool) []string {
	out := make([]string, len(lines))
	copy(out, lines)

	less := func(i, j int) bool {
		a, b := out[i], out[j]
		if ignoreCase {
			a = strings.ToLower(a)
			b = strings.ToLower(b)
		}
		return a < b
	}
	sort.SliceStable(out, func(i, j int) bool {
		if reverse {
			return !less(i, j)
		}
		return less(i, j)
	})
	if unique {
		out = dedupe(out)
	}
	return out
}

// SortByLength 按行长度排序，长度相同再按字典序。
func SortByLength(lines []string, reverse bool) []string {
	out := make([]string, len(lines))
	copy(out, lines)
	sort.SliceStable(out, func(i, j int) bool {
		if len(out[i]) == len(out[j]) {
			if reverse {
				return out[i] > out[j]
			}
			return out[i] < out[j]
		}
		if reverse {
			return len(out[i]) > len(out[j])
		}
		return len(out[i]) < len(out[j])
	})
	return out
}

// SortNumeric 按行首数字自然排序，没有数字的行排最前。
func SortNumeric(lines []string, reverse bool) []string {
	out := make([]string, len(lines))
	copy(out, lines)
	sort.SliceStable(out, func(i, j int) bool {
		ni, _ := leadingNumber(out[i])
		nj, _ := leadingNumber(out[j])
		if ni == nj {
			if reverse {
				return out[i] > out[j]
			}
			return out[i] < out[j]
		}
		if reverse {
			return ni > nj
		}
		return ni < nj
	})
	return out
}

func dedupe(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}
	out := lines[:1]
	for _, l := range lines[1:] {
		if l != out[len(out)-1] {
			out = append(out, l)
		}
	}
	return out
}

// leadingNumber 提取行首连续数字，用于数值排序。
func leadingNumber(s string) (int, bool) {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0, false
	}
	n := 0
	for _, c := range s[:i] {
		n = n*10 + int(c-'0')
	}
	return n, true
}
