// Package volume defines domain values and invariants for a block volume.
package volume

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidGeometry = errors.New("invalid volume geometry")
	ErrVolumeShrink    = errors.New("volume shrink is unsupported")
	ErrInvalidRange    = errors.New("invalid block range")
)

// Geometry describes the capacity and fixed addressing units of a raw volume.
type Geometry struct {
	SizeBytes       int64
	SectorSizeBytes int64
	ChunkSizeBytes  int64
}

// Validate checks geometry before it is used for addressing.
func (g Geometry) Validate() error {
	if g.SizeBytes <= 0 || g.SectorSizeBytes <= 0 || g.ChunkSizeBytes <= 0 {
		return fmt.Errorf("%w: capacity, sector size and chunk size must be positive", ErrInvalidGeometry)
	}
	if g.SizeBytes%g.SectorSizeBytes != 0 || g.ChunkSizeBytes%g.SectorSizeBytes != 0 {
		return fmt.Errorf("%w: capacity and chunk size must be sector-aligned", ErrInvalidGeometry)
	}
	return nil
}

// Grow returns a larger geometry or the existing geometry on an equal-size retry.
func (g Geometry) Grow(sizeBytes int64) (Geometry, error) {
	if err := g.Validate(); err != nil {
		return Geometry{}, err
	}
	if sizeBytes < g.SizeBytes {
		return Geometry{}, ErrVolumeShrink
	}
	g.SizeBytes = sizeBytes
	if err := g.Validate(); err != nil {
		return Geometry{}, err
	}
	return g, nil
}

// CheckRange validates a nonempty, sector-aligned block I/O request.
func (g Geometry) CheckRange(offset, length int64) error {
	if err := g.Validate(); err != nil {
		return err
	}
	if offset < 0 || length <= 0 || offset > g.SizeBytes || length > g.SizeBytes-offset {
		return ErrInvalidRange
	}
	if offset%g.SectorSizeBytes != 0 || length%g.SectorSizeBytes != 0 {
		return ErrInvalidRange
	}
	return nil
}
