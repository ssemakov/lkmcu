package lab

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/ssemakov/lkmcu/labs/audio/exercises"
)

func TestMixUsesLearnerOutputForEachBlock(t *testing.T) {
	c, err := DefaultMix("silent")
	if err != nil {
		t.Fatal(err)
	}
	c.Duration = 2 * BlockTime
	c.Gains = []float32{0, -1}
	c.Clip = true
	f := unfinishedFunctions()
	f.Sine = func(rate, n int, frequency, amplitude float64) []float32 {
		if rate != SampleRate || frequency != 1000 || amplitude != 0.5 || n != 2*BlockSamples {
			t.Fatal("wrong tone fixture parameters")
		}
		x := make([]float32, n)
		x[0], x[BlockSamples] = 0.5, -0.5
		return x
	}
	calls := 0
	f.MixAligned = func(dst []float32, sources []exercises.MixSource) error {
		if len(dst) != BlockSamples || len(sources) != 2 ||
			len(sources[0].Samples) != BlockSamples || len(sources[1].Samples) != BlockSamples {
			t.Fatal("learner did not receive aligned blocks")
		}
		if sources[0].Gain != 0 || sources[1].Gain != -1 {
			t.Fatalf("wrong gains on block %d", calls)
		}
		want := float32(0.5)
		if calls == 1 {
			want = -0.5
		}
		if sources[0].Samples[0] != want || sources[1].Samples[0] != 0 {
			t.Fatalf("wrong input offset on block %d", calls)
		}
		sources[0].Samples[0] = 3
		sources[0].Gain = 123
		clear(dst)
		dst[0] = 20 + float32(calls)
		calls++
		return nil
	}
	f.HardClip = func(samples []float32) []float32 {
		if samples[0] != 20 || samples[BlockSamples] != 21 {
			t.Fatal("clip did not receive the learner's raw sum")
		}
		samples[0], samples[BlockSamples] = 1, 1
		return samples
	}
	e, err := BuildMix(c, f)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || e.Mix.Registered != 2 || e.Mix.NonSilent != 1 || len(e.Stages) != 4 {
		t.Fatalf("unexpected calls, counts, or stages: %d, %+v, %d", calls, e.Mix, len(e.Stages))
	}
	if e.Stages[0].Samples[0] != 0.5 || *e.Stages[0].SourceGain != 0 {
		t.Fatal("learner writes changed the original input snapshot")
	}
	raw := e.Stages[2]
	if raw.Samples[0] != 20 || raw.Samples[BlockSamples] != 21 || raw.OverRange != 2 ||
		e.PlaybackGain != 0.9/21 || e.Stages[3].OverRange != 0 {
		t.Fatal("raw and clipped output or shared listening gain was not preserved")
	}
	var report bytes.Buffer
	if err := RenderReport(&report, e); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Phase 02 · Mixing", "2 registered · 1 non-silent before gain", "Source 1 · 1000 Hz ×0", "mixed.wav", "clipped.wav"} {
		if !strings.Contains(report.String(), want) {
			t.Errorf("report missing %q", want)
		}
	}
}

func TestNoiseSourcesHaveReproducibleDistinctPrefixes(t *testing.T) {
	c, err := DefaultMix("noise")
	if err != nil {
		t.Fatal(err)
	}
	c.Duration = BlockTime
	c.Seed = 0
	f := unfinishedFunctions()
	f.MixAligned = func(dst []float32, _ []exercises.MixSource) error {
		clear(dst)
		return nil
	}
	short, err := BuildMix(c, f)
	if err != nil {
		t.Fatal(err)
	}
	c.Duration *= 2
	long, err := BuildMix(c, f)
	if err != nil {
		t.Fatal(err)
	}
	if short.Mix.NoiseSeed == nil || *short.Mix.NoiseSeed != 0 ||
		slices.Equal(short.Stages[0].Samples, short.Stages[1].Samples) {
		t.Fatal("seed was lost or sources contain identical noise")
	}
	for i := range c.Sources {
		if !slices.Equal(short.Stages[i].Samples, long.Stages[i].Samples[:BlockSamples]) {
			t.Fatalf("noise source %d changed its prefix when duration changed", i+1)
		}
	}
}

func TestMixRejectsAnUnwrittenDestination(t *testing.T) {
	c, err := DefaultMix("empty")
	if err != nil {
		t.Fatal(err)
	}
	f := unfinishedFunctions()
	f.MixAligned = func(dst []float32, _ []exercises.MixSource) error {
		clear(dst[:10])
		return nil
	}
	_, err = BuildMix(c, f)
	if err == nil || !strings.Contains(err.Error(), "block 0 returned non-finite sample at index 10") {
		t.Fatalf("want a block and sample error, got %v", err)
	}
}
