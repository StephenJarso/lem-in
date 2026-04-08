package solver

import (
    "reflect"
    "testing"
)

func TestDistributedAnts(t *testing.T) {
    paths := [][]string{
        {"start", "A", "end"},
        {"start", "B", "end"},
    }
    ants := 4

    result := DistributedAnts(ants, paths)

    // Check total ants assigned
    total := 0
    for _, info := range result {
        total += info.AntCount
    }
    if total != ants {
        t.Errorf("Expected %d ants assigned, got %d", ants, total)
    }

    // Check that all paths are assigned at least one ant (for this case)
    expected := []int{2, 2}
    got := []int{result[0].AntCount, result[1].AntCount}
    if !reflect.DeepEqual(expected, got) {
        t.Errorf("Expected ant distribution %v, got %v", expected, got)
    }
}