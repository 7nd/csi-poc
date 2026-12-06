package volume

import (
	"errors"
	"math"
	"testing"
)

func TestGeometryGrow(t *testing.T) {
	old := Geometry{SizeBytes: 4096, SectorSizeBytes: 512, ChunkSizeBytes: 1048576}
	got, err := old.Grow(4608)
	if err != nil {
		t.Fatal(err)
	}
	if got.SizeBytes != 4608 || got.SectorSizeBytes != old.SectorSizeBytes || got.ChunkSizeBytes != old.ChunkSizeBytes {
		t.Fatalf("unexpected geometry: %+v", got)
	}
	if err := got.CheckRange(4096, 512); err != nil {
		t.Fatalf("new range rejected: %v", err)
	}
	if err := old.CheckRange(4096, 512); !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("old size accepted new range: %v", err)
	}
	if retry, err := got.Grow(4608); err != nil || retry != got {
		t.Fatalf("equal-size retry: %+v, %v", retry, err)
	}
	if _, err := got.Grow(4096); !errors.Is(err, ErrVolumeShrink) {
		t.Fatalf("shrink result: %v", err)
	}
	if _, err := got.Grow(4609); !errors.Is(err, ErrInvalidGeometry) {
		t.Fatalf("unaligned grow result: %v", err)
	}
}

func TestGeometryRejectsOverflowingRange(t *testing.T) {
	geometry := Geometry{
		SizeBytes: math.MaxInt64 - 511, SectorSizeBytes: 512, ChunkSizeBytes: 1048576,
	}
	if err := geometry.CheckRange(geometry.SizeBytes-512, 1024); !errors.Is(err, ErrInvalidRange) {
		t.Fatalf("overflowing range result: %v", err)
	}
}
