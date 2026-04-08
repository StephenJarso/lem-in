package parser

import "testing"

func TestGetFiles(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{"valid file", []string{"test.txt"}, false},
		{"no args", []string{}, true},
		{"too many args", []string{"a.txt", "b.txt"}, true},
		{"invalid extension", []string{"test.pdf"}, true},
	}

	for _, tt := range tests {
		_, err := GetFiles(tt.args)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: expected error=%v, got %v", tt.name, tt.wantErr, err)
		}
	}
}

func TestGetAnts(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		want    int
		wantErr bool
	}{
		{"valid ants", []string{"5"}, 5, false},
		{"invalid number", []string{"abc"}, 0, true},
		{"empty input", []string{}, 0, true},
	}

	for _, tt := range tests {
		got, err := GetAnts(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: expected error=%v, got %v", tt.name, tt.wantErr, err)
		}
		if got != tt.want {
			t.Errorf("%s: expected %d, got %d", tt.name, tt.want, got)
		}
	}
}

func TestParseValid(t *testing.T) {
	input := []string{
		"3",
		"##start",
		"A 0 0",
		"B 1 0",
		"##end",
		"C 2 0",
		"A-B",
		"B-C",
	}

	graph, ants, err := Parse(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(ants) != 3 {
		t.Errorf("expected 3 ants, got %d", len(ants))
	}

	if graph.Start == nil || graph.Start.Name != "A" {
		t.Errorf("start room incorrect")
	}

	if graph.End == nil || graph.End.Name != "C" {
		t.Errorf("end room incorrect")
	}

	if len(graph.Rooms) != 3 {
		t.Errorf("expected 3 rooms, got %d", len(graph.Rooms))
	}
}

func TestParseMissingStart(t *testing.T) {
	input := []string{
		"3",
		"A 0 0",
		"B 1 0",
		"##end",
		"C 2 0",
		"A-B",
		"B-C",
	}

	_, _, err := Parse(input)

	if err == nil {
		t.Errorf("expected error for missing start")
	}
}

func TestParseInvalidCoordinates(t *testing.T) {
	input := []string{
		"3",
		"##start",
		"A x y",
		"##end",
		"B 1 1",
	}

	_, _, err := Parse(input)

	if err == nil {
		t.Errorf("expected error for invalid coordinates")
	}
}

func TestParseInvalidLink(t *testing.T) {
	input := []string{
		"3",
		"##start",
		"A 0 0",
		"##end",
		"B 1 1",
		"A-C", // C does not exist
	}

	_, _, err := Parse(input)

	if err == nil {
		t.Errorf("expected error for invalid link")
	}
}

