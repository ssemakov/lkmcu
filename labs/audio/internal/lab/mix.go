package lab

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/ssemakov/lkmcu/labs/audio/exercises"
)

const maxMixSources = 8

type MixConfig struct {
	Scenario   string
	Duration   time.Duration
	Amplitude  float64
	Sources    int
	Gains      []float32
	Seed       uint64
	Clip       bool
	Prediction string
	Note       string
}

type MixSummary struct {
	Scenario   string  `json:"scenario"`
	Registered int     `json:"registered"`
	NonSilent  int     `json:"non_silent"`
	NoiseSeed  *uint64 `json:"noise_seed,omitempty"`
}

type mixPreset struct {
	sources    int
	minSources int
	amplitude  float64
}

var mixPresets = map[string]mixPreset{
	"empty":    {sources: 0, amplitude: 0.5},
	"single":   {sources: 1, amplitude: 0.5},
	"in-phase": {sources: 2, amplitude: 0.5},
	"opposite": {sources: 2, amplitude: 0.5},
	"silent":   {sources: 2, amplitude: 0.5},
	"tones":    {sources: 3, minSources: 2, amplitude: 0.5},
	"noise":    {sources: 4, minSources: 2, amplitude: 0.5},
	"worst":    {sources: 4, minSources: 1, amplitude: 1},
}

func DefaultMix(scenario string) (MixConfig, error) {
	p, ok := mixPresets[scenario]
	if !ok {
		return MixConfig{}, fmt.Errorf("mix scenario must be empty, single, in-phase, opposite, silent, tones, noise, or worst")
	}
	return MixConfig{Scenario: scenario, Duration: time.Second, Sources: p.sources, Amplitude: p.amplitude, Seed: 1}, nil
}

func (c MixConfig) validate() error {
	p, ok := mixPresets[c.Scenario]
	if !ok {
		return fmt.Errorf("unknown mix scenario %q", c.Scenario)
	}
	if p.minSources == 0 && c.Sources != p.sources {
		return fmt.Errorf("%s uses exactly %d sources", c.Scenario, p.sources)
	}
	if p.minSources > 0 && (c.Sources < p.minSources || c.Sources > maxMixSources) {
		return fmt.Errorf("%s uses %d to %d sources", c.Scenario, p.minSources, maxMixSources)
	}
	if c.Duration < BlockTime || c.Duration > 2*time.Second || c.Duration%BlockTime != 0 {
		return fmt.Errorf("mix duration must be a multiple of 20ms, from 20ms to 2s")
	}
	if !finite(c.Amplitude) || c.Amplitude < 0 || c.Amplitude > 16 {
		return fmt.Errorf("amplitude must be finite and between 0 and 16")
	}
	if len(c.Gains) != 0 && len(c.Gains) != c.Sources {
		return fmt.Errorf("provide exactly %d source gains", c.Sources)
	}
	for _, gain := range c.Gains {
		if !finite(float64(gain)) || math.Abs(float64(gain)) > 16 {
			return fmt.Errorf("source gains must be finite and between -16 and 16")
		}
	}
	return nil
}

// BuildMix builds aligned fixtures, then calls the learner once per output block.
func BuildMix(c MixConfig, f Functions) (*Experiment, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	n := int(c.Duration/BlockTime) * BlockSamples
	e := &Experiment{
		Version: 2, CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Config: Config{Signal: "mix-" + c.Scenario, Duration: c.Duration, Amplitude: c.Amplitude,
			Clip: c.Clip, Prediction: c.Prediction, Note: c.Note},
		SampleRate: SampleRate, BlockSamples: BlockSamples, PlaybackGain: 0.1,
		Mix: &MixSummary{Scenario: c.Scenario, Registered: c.Sources},
	}
	if c.Scenario == "noise" {
		e.Mix.NoiseSeed = &c.Seed
	}

	sources := make([]exercises.MixSource, c.Sources)
	for i := range sources {
		id := fmt.Sprintf("source-%d", i+1)
		name := fmt.Sprintf("Source %d", i+1)
		gain := float32(1)
		if c.Scenario == "opposite" && i == 1 {
			gain = -1
		}
		if len(c.Gains) != 0 {
			gain = c.Gains[i]
		}

		var samples []float32
		switch {
		case c.Scenario == "noise":
			random := rand.New(rand.NewPCG(c.Seed, uint64(i)))
			samples = make([]float32, n)
			for j := range samples {
				samples[j] = float32(c.Amplitude * (2*random.Float64() - 1))
			}
			name += " · noise"
		case c.Scenario == "silent" && i == 1:
			samples = make([]float32, n)
			name += " · silence"
		default:
			frequency := 1000
			if c.Scenario == "tones" {
				frequency = 440 + 137*i
			}
			var err error
			if i > 0 && c.Scenario != "tones" {
				samples = sources[0].Samples
			} else {
				samples, err = callSamples(name+" sine generator", n, func() []float32 {
					return f.Sine(SampleRate, n, float64(frequency), c.Amplitude)
				})
				if err != nil {
					return nil, err
				}
				samples = slices.Clone(samples)
			}
			name += fmt.Sprintf(" · %d Hz", frequency)
		}

		sources[i] = exercises.MixSource{Samples: samples, Gain: gain}
		if slices.ContainsFunc(samples, func(v float32) bool { return v != 0 }) {
			e.Mix.NonSilent++
		}
		e.Stages = append(e.Stages, Stage{ID: id, Name: name, Samples: samples, SourceGain: &gain, WAV: id + ".wav"})
	}

	mixed, err := mixBlocks(n, sources, f.MixAligned)
	if err != nil {
		return nil, err
	}
	e.Stages = append(e.Stages, Stage{ID: "mixed", Name: "Raw sum", Samples: mixed, WAV: "mixed.wav"})
	if c.Clip {
		clipped, err := callSamples("HardClip", n, func() []float32 {
			return f.HardClip(slices.Clone(mixed))
		})
		if err != nil {
			return nil, err
		}
		e.Stages = append(e.Stages, Stage{ID: "clipped", Name: "Hard clipped", Samples: clipped, WAV: "clipped.wav"})
	}
	e.measureStages(f)
	return e, nil
}

func mixBlocks(n int, sources []exercises.MixSource, mix func([]float32, []exercises.MixSource) error) (samples []float32, err error) {
	result := make([]float32, n)
	block := make([]exercises.MixSource, len(sources))
	inputs := make([][]float32, len(sources))
	for i := range sources {
		inputs[i] = make([]float32, BlockSamples)
	}
	start := 0
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("MixAligned at block %d: %v", start/BlockSamples, p)
		}
	}()
	for ; start < n; start += BlockSamples {
		end := start + BlockSamples
		for i, source := range sources {
			copy(inputs[i], source.Samples[start:end])
			block[i] = exercises.MixSource{Samples: inputs[i], Gain: source.Gain}
		}
		// A sentinel exposes implementations that leave part of dst unwritten.
		dst := result[start:end:end]
		for i := range dst {
			dst[i] = float32(math.NaN())
		}
		if err := mix(dst, block); err != nil {
			return nil, fmt.Errorf("MixAligned at block %d: %w", start/BlockSamples, err)
		}
		if err := validateSamples(fmt.Sprintf("MixAligned at block %d", start/BlockSamples), BlockSamples, dst); err != nil {
			return nil, err
		}
	}
	return result, nil
}
