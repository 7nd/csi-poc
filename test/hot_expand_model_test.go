package hotexpand

import (
	"fmt"
	"testing"
)

type record struct {
	kind    string
	id      string
	size    int
	offset  int
	payload byte
}

type image struct {
	size  int
	bytes map[int]byte
	grows map[string]int
}

func replay(initialSize int, entries []record, through int) (image, error) {
	out := image{size: initialSize, bytes: map[int]byte{}, grows: map[string]int{}}
	if through < 0 || through > len(entries) {
		return out, fmt.Errorf("archive does not cover requested position")
	}
	for i, entry := range entries[:through] {
		switch entry.kind {
		case "grow":
			if prior, ok := out.grows[entry.id]; ok {
				if prior != entry.size {
					return out, fmt.Errorf("conflicting grow replay at position %d", i+1)
				}
				continue
			}
			if entry.id == "" || entry.size <= out.size {
				return out, fmt.Errorf("invalid grow at position %d", i+1)
			}
			out.size = entry.size
			out.grows[entry.id] = entry.size
		case "write":
			if entry.offset < 0 || entry.offset >= out.size {
				return out, fmt.Errorf("write outside geometry at position %d", i+1)
			}
			out.bytes[entry.offset] = entry.payload
		case "point":
		default:
			return out, fmt.Errorf("unknown WAL record at position %d", i+1)
		}
	}
	return out, nil
}

func TestRestoreBeforeAndAfterGrow(t *testing.T) {
	entries := []record{
		{kind: "write", offset: 2, payload: 7},
		{kind: "point", id: "A"},
		{kind: "grow", id: "resize", size: 12},
		{kind: "point", id: "after-commit"},
		{kind: "grow", id: "resize", size: 12},
		{kind: "write", offset: 9, payload: 8},
		{kind: "point", id: "B"},
		{kind: "write", offset: 10, payload: 9},
	}
	for _, tc := range []struct {
		name      string
		position  int
		wantSize  int
		wantBytes int
		wantNew   byte
	}{
		{name: "before", position: 2, wantSize: 8, wantBytes: 1},
		{name: "committed", position: 4, wantSize: 12, wantBytes: 1},
		{name: "after", position: 7, wantSize: 12, wantBytes: 2, wantNew: 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := replay(8, entries, tc.position)
			if err != nil {
				t.Fatal(err)
			}
			if got.size != tc.wantSize || len(got.bytes) != tc.wantBytes ||
				got.bytes[2] != 7 || got.bytes[9] != tc.wantNew || got.bytes[10] != 0 {
				t.Fatalf("restore at %d: unexpected image %+v", tc.position, got)
			}
		})
	}
}

func TestRejectInvalidReplay(t *testing.T) {
	for _, tc := range []struct {
		name    string
		entries []record
		through int
	}{
		{name: "missing tail", entries: []record{{kind: "point"}}, through: 2},
		{name: "write before grow", entries: []record{{kind: "write", offset: 9}}, through: 1},
		{name: "unknown geometry", entries: []record{{kind: "future-geometry"}}, through: 1},
		{name: "shrink", entries: []record{{kind: "grow", id: "resize", size: 4}}, through: 1},
		{name: "conflicting retry", entries: []record{
			{kind: "grow", id: "resize", size: 12},
			{kind: "grow", id: "resize", size: 16},
		}, through: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := replay(8, tc.entries, tc.through); err == nil {
				t.Fatal("invalid replay was accepted")
			}
		})
	}
}
