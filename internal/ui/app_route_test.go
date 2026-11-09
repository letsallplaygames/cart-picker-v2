package ui

import (
	"reflect"
	"sort"
	"testing"

	"pickcart/internal/domain"
)

func TestPickItemLessFollowsRoute(t *testing.T) {
	t.Parallel()

	locations := []string{
		"UNKN", "E1", "F2", "F1", "D2.2", "D1.1", "D2.1", "G1", "G3", "A1", "A2.1", "A2.2",
		"Y5.2", "Y5.1", "B3", "B1", "C1", "C2", "XYZ", "",
	}
	want := []string{
		"D1.1", "D2.1", "D2.2", "G3", "G1", "C2", "C1", "B1", "B3",
		"A2.2", "A2.1", "A1", "Y5.1", "Y5.2", "F1", "F2", "E1", "XYZ", "UNKN", "",
	}

	items := make([]domain.PickItem, len(locations))
	for i, loc := range locations {
		items[i] = domain.PickItem{Location: loc}
	}
	sort.SliceStable(items, func(i, j int) bool { return pickItemLess(items[i], items[j]) })

	got := make([]string, len(items))
	for i, item := range items {
		got[i] = item.Location
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("route order\n got: %v\nwant: %v", got, want)
	}
}
