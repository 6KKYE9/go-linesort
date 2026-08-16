package main

import (
	"reflect"
	"testing"
)

func TestSortLines(t *testing.T) {
	in := []string{"banana", "apple", "cherry"}
	got := SortLines(in, false, false, false)
	want := []string{"apple", "banana", "cherry"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSortLinesReverse(t *testing.T) {
	in := []string{"a", "b", "c"}
	got := SortLines(in, true, false, false)
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSortLinesUnique(t *testing.T) {
	in := []string{"a", "b", "a", "c"}
	got := SortLines(in, false, false, true)
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSortIgnoreCase(t *testing.T) {
	in := []string{"Banana", "apple"}
	got := SortLines(in, false, true, false)
	want := []string{"apple", "Banana"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSortByLength(t *testing.T) {
	in := []string{"aa", "a", "aaa"}
	got := SortByLength(in, false)
	want := []string{"a", "aa", "aaa"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestSortNumeric(t *testing.T) {
	in := []string{"10.txt", "2.txt", "1.txt"}
	got := SortNumeric(in, false)
	want := []string{"1.txt", "2.txt", "10.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestLeadingNumber(t *testing.T) {
	n, ok := leadingNumber("123abc")
	if !ok || n != 123 {
		t.Errorf("got %d %v", n, ok)
	}
	if _, ok := leadingNumber("abc"); ok {
		t.Error("should not detect number")
	}
}
