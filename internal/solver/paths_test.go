package solver

import "testing"

func TestGetBestPathSet(t *testing.T) {
    links := map[string][]string{
        "0": {"1", "5"},
        "1": {"0", "2"},
        "2": {"1", "3"},
        "3": {"2"},
        "5": {"0", "6"},
        "6": {"5"},
    }
    paths := GetBestPathSet(2, "0", "3", links)
    if len(paths) == 0 {
        t.Errorf("Expected at least one path, got %v", paths)
    }
}