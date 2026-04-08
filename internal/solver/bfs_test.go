package solver

import "testing"

func TestFindShortestPath(t *testing.T) {
	links := map[string][]string{
		"0":  {"1", "5", "9", "10"},
		"1":  {"0", "2", "3", "11"},
		"2":  {"1", "3", "9"},
		"3":  {"1", "2", "3", "5"},
		"5":  {"0", "6", "3"},
		"6":  {"5", "7"},
		"7":  {"6", "8"},
		"8":  {"7"},
		"9":  {"0", "2"},
		"10": {"0", "16"},
		"11": {"1", "12"},
		"12": {"11", "13"},
		"13": {"12", "14"},
		"14": {"13", "15"},
		"15": {"14", "1"},
		"16": {"10", "7"},
	}
	used := make(map[string]bool)
	path := FindShortestPath("0", "8", links, used)
	if path == nil || path[len(path)-1] != "8" {
		t.Errorf("Expected a path to 8, got %v", path)
	}
}
