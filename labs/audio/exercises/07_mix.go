package exercises

import (
	"errors"
)

// MixSource holds mono PCM on the destination's sample grid and its linear gain.
type MixSource struct {
	Samples []float32
	Gain    float32
}

// MixAligned overwrites dst with the raw, gain-weighted sum. The caller supplies
// equally sized source slices, aligned at index zero, and separate dst storage.
// Empty sources produce silence. A length mismatch returns an error before
// writing any samples. Preserve the source samples and gains.
//
// Source samples, gains and the sum are finite and fit in float32. Negative and
// zero gain are valid. Preserve over-range samples for downstream range
// management. The previous contents of dst are unspecified.
// The lab calls this once per 960-sample block. Tests also use short slices.
func MixAligned(dst []float32, sources []MixSource) error {
	dstLen := len(dst)

	for _, src := range sources {
		if len(src.Samples) != dstLen {
			return errors.New("dst length must match each source length")
		}
	}

	clear(dst)

	for _, src := range sources {
		for i := range dst {
			dst[i] += src.Samples[i] * src.Gain
		}
	}

	return nil
}
