package exercises_test

import (
	"slices"
	"testing"

	"github.com/ssemakov/lkmcu/labs/audio/exercises"
)

func TestLesson07_OneSourceAndEmptyMix(t *testing.T) {
	defer pending(t)
	input := []float32{0.5, -0.25, 1}
	for _, tc := range []struct {
		name    string
		sources []exercises.MixSource
		want    []float32
	}{
		{"unity gain", []exercises.MixSource{{Samples: input, Gain: 1}}, []float32{0.5, -0.25, 1}},
		{"quarter gain", []exercises.MixSource{{Samples: input, Gain: 0.25}}, []float32{0.125, -0.0625, 0.25}},
		{"zero gain", []exercises.MixSource{{Samples: input, Gain: 0}}, []float32{0, 0, 0}},
		{"no sources", nil, []float32{0, 0, 0}},
	} {
		dst := []float32{7, 8, 9}
		if err := exercises.MixAligned(dst, tc.sources); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if !slices.Equal(dst, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, dst, tc.want)
		}
		if !slices.Equal(input, []float32{0.5, -0.25, 1}) {
			t.Fatal("mix modified its source samples")
		}
	}
}

func TestLesson07_LengthMismatchLeavesDestinationUntouched(t *testing.T) {
	defer pending(t)
	for _, length := range []int{2, 4} {
		dst := []float32{7, 8, 9}
		sources := []exercises.MixSource{
			{Samples: []float32{1, 2, 3}, Gain: 1},
			{Samples: make([]float32, length), Gain: 1},
		}
		if err := exercises.MixAligned(dst, sources); err == nil {
			t.Errorf("accepted a source of length %d for a 3-sample destination", length)
		}
		if !slices.Equal(dst, []float32{7, 8, 9}) {
			t.Fatal("mix wrote to dst before checking all source lengths")
		}
	}
}

func TestLesson08_InPhaseReinforcement(t *testing.T) {
	defer pending(t)
	x := []float32{-0.75, 0, 0.25, 0.75}
	assertMix(t, []exercises.MixSource{{Samples: x, Gain: 1}, {Samples: x, Gain: 1}},
		[]float32{-1.5, 0, 0.5, 1.5})
}

func TestLesson09_OppositePolarityAndUnequalGains(t *testing.T) {
	defer pending(t)
	x := []float32{0.75, -0.5, 0.25}
	assertMix(t, []exercises.MixSource{{Samples: x, Gain: 1}, {Samples: x, Gain: -1}},
		[]float32{0, 0, 0})
	assertMix(t, []exercises.MixSource{{Samples: x, Gain: 1}, {Samples: x, Gain: -0.5}},
		[]float32{0.375, -0.25, 0.125})
}

func TestLesson10_SilentSourceDoesNotAttenuate(t *testing.T) {
	defer pending(t)
	assertMix(t, []exercises.MixSource{
		{Samples: []float32{0, 0, 0}, Gain: 1},
		{Samples: []float32{0.5, -0.25, -0.5}, Gain: 1},
		{Samples: []float32{0.75, 0.75, 0.75}, Gain: 0},
	}, []float32{0.5, -0.25, -0.5})
}

func TestLesson11_DistinctSourcesAndWorstCase(t *testing.T) {
	defer pending(t)
	assertMix(t, []exercises.MixSource{
		{Samples: []float32{0.5, 0.25, -0.5}, Gain: 2},
		{Samples: []float32{0, 0.5, 0.75}, Gain: -1},
		{Samples: []float32{0.25, -1, 0}, Gain: 0.5},
	}, []float32{1.125, -0.5, -1.75})
	worst := make([]exercises.MixSource, 8)
	for i := range worst {
		worst[i] = exercises.MixSource{Samples: []float32{1, -1, 0.25}, Gain: 1}
	}
	assertMix(t, worst, []float32{8, -8, 2})
	// An over-range source can cancel with another source before range management.
	assertMix(t, []exercises.MixSource{
		{Samples: []float32{1.5, -2}, Gain: 1},
		{Samples: []float32{-1, 1.5}, Gain: 1},
	}, []float32{0.5, -0.5})
}

func TestLesson12_MixerBlockAndOwnership(t *testing.T) {
	defer pending(t)
	input := make([]float32, 960)
	input[0], input[len(input)-1] = -0.25, 0.75
	dst := make([]float32, 960)
	sources := []exercises.MixSource{{Samples: input, Gain: 2}}
	if err := exercises.MixAligned(dst, sources); err != nil {
		t.Fatal(err)
	}
	for i, v := range input {
		if dst[i] != 2*v {
			t.Fatalf("sample %d: got %g, want %g", i, dst[i], 2*v)
		}
	}
	if sources[0].Gain != 2 || len(sources[0].Samples) != 960 || input[0] != -0.25 || input[959] != 0.75 {
		t.Fatal("mix changed its source")
	}
	if err := exercises.MixAligned(dst, nil); err != nil {
		t.Fatal(err)
	}
	for i, v := range dst {
		if v != 0 {
			t.Fatalf("empty tick retained %g at sample %d", v, i)
		}
	}
}

func assertMix(t *testing.T, sources []exercises.MixSource, want []float32) {
	t.Helper()
	dst := make([]float32, len(want))
	if err := exercises.MixAligned(dst, sources); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(dst, want) {
		t.Errorf("got %v, want %v", dst, want)
	}
}
