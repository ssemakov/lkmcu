// Package course holds the audio lab lessons and hints.
package course

import (
	"embed"
	"fmt"
)

//go:embed content/*.md
var content embed.FS

type Lesson struct {
	ID    int
	Phase int
	Title string
	File  string
	Slug  string
	Hints []string
}

var Lessons = []Lesson{
	{1, 1, "Samples and time", "01_time.go", "01-time", []string{
		"A sample rate counts values per second PER CHANNEL. Convert the duration to seconds before relating the two units.",
		"Multiply the rate by the fractional number of seconds. A time.Duration's underlying unit is nanoseconds; converting it to int seconds first loses subsecond time.",
		"Pseudocode: express the duration as a fraction of one second, multiply by rate, discard the fractional sample. For stereo, the number of scalar values is twice the samples per channel.",
	}},
	{2, 1, "What samples represent", "02_signal.go", "02-signal", []string{
		"The sine function expects an angle in radians. Frequency describes cycles per second. Work out the time of sample i.",
		"At time t, a phase-zero sine is amplitude × sin(2π × frequency × t). Use the absolute sample index, not i modulo 960.",
		"Allocate the requested length. For each i: t = float64(i)/float64(sampleRate); calculate the angle and sine in float64, then store float32. Do not clamp.",
	}},
	{3, 1, "Measuring a block", "03_levels.go", "03-levels", []string{
		"Peak concerns the largest magnitude, including negative excursions. RMS measures energy without cancellation of opposite signs.",
		"RMS means square each sample, average those squares, then take the square root. A constant ±0.5 has RMS 0.5; a unit impulse in four samples has RMS 0.5.",
		"Handle an empty slice before division. Peak: track the maximum absolute value. RMS: convert each sample to float64 before squaring, sum, divide by count, then take the square root.",
	}},
	{4, 1, "Gain and dBFS", "04_gain.go", "04-gain", []string{
		"Gain changes each signed value. A negative gain flips polarity. dB compares magnitudes on a logarithmic scale.",
		"For amplitudes, dB = 20 × log10(abs(amplitude)/1.0). Zero is negative infinity. Multiplying amplitude by 2 adds about 6.02 dB.",
		"Allocate independent output for ApplyGain, including gain=1. Calculate products in float64 and convert for storage. For AmplitudeDB, handle zero, then use the logarithm of the magnitude. Do not clamp either function.",
	}},
	{5, 1, "Beyond full scale", "05_clip.go", "05-clip", []string{
		"An internal value of 1.5 is representable in float32. Hard clipping is an explicit operation that changes the signal's shape.",
		"Values above +1 become +1; values below -1 become -1. Leave every in-range value alone. Make independent output storage.",
		"For each input value, choose the lower boundary, upper boundary, or the original value according to its range. The input must remain unchanged so the report can compare stages.",
	}},
	{6, 1, "Your PCM contract", "06_contract.go", "06-contract", []string{
		"Describe what crosses the mixer boundary: rate, channels, memory layout, type, and the interval represented by one block.",
		"Use the study plan's 48 kHz, mono float32, 20 ms format. Internal floating-point headroom is different from the final output ceiling.",
		"The contract uses 960 samples per channel, Layout=mono, SampleType=float32, permits finite over-range values, and excludes NaN/Inf. Write why output range management comes after summation in your paragraph.",
	}},
	{7, 2, "One source and an empty mix", "07_mix.go", "07-one-source", []string{
		"Each destination slot represents one instant. Which source values share that instant?",
		"Validate all lengths first. Then treat every destination sample as a fresh sum that starts at zero.",
		"For each index in dst, start an accumulator at zero, add the contribution at that index from each source, and assign the result to dst. An empty set still writes every destination slot.",
	}},
	{8, 2, "In-phase reinforcement", "07_mix.go", "08-in-phase", []string{
		"At an index where both inputs have value x and both gains are 1, add x to itself.",
		"Doubling all values doubles peak and RMS. Look at the gain-to-dB relationship from lesson 4.",
		"If your sum plateaus at 1, check where clipping happens. Keep the raw sum intact, then use the optional clipping comparison.",
	}},
	{9, 2, "Opposite polarity", "07_mix.go", "09-opposite", []string{
		"Apply each gain before adding. A gain of -1 reverses the sign of that source's contribution.",
		"Two copies with equal and opposite weights cancel sample for sample. An unequal weight leaves a scaled copy.",
		"If the source curves overlap in the report, check their gain labels. The plot and player display the original input PCM before weights are applied.",
	}},
	{10, 2, "A silent source joins", "07_mix.go", "10-silence", []string{
		"A zero PCM sample contributes zero at any finite gain.",
		"Compare the same input in single and silent. Only the registered count changes.",
		"Check the raw sum's peak and RMS before drawing a conclusion from listening. Non-silent counts measure source PCM before gains, so a muted source can still count.",
	}},
	{11, 2, "Different signals and worst case", "07_mix.go", "11-many-sources", []string{
		"Equal peaks from different sources need not occur at the same index. Equal and identical signals are different conditions.",
		"Squaring the sum produces squared terms and cross terms. If the cross terms average near zero, squared RMS adds.",
		"With equal-level uncorrelated sources at unity gain, compare RMS with the input RMS times sqrt(N). For identical sources at unity gain, compare both RMS and peak with N times the input.",
	}},
	{12, 2, "Your summing contract", "07_mix.go", "12-sum-contract", []string{
		"State the caller's responsibilities for format, length, alignment, and destination storage.",
		"Describe what happens to dst on success, when there are no sources, and when a length differs.",
		"Write down which value represents the raw sum and where the later output ceiling is enforced. Keep decisions about missing PCM, timing, and AGC open.",
	}},
}

func Get(id int) (Lesson, error) {
	if id < 1 || id > len(Lessons) {
		return Lesson{}, fmt.Errorf("lesson must be between 1 and %d", len(Lessons))
	}
	return Lessons[id-1], nil
}

func (l Lesson) Text() (string, error) {
	b, err := content.ReadFile("content/" + l.Slug + ".md")
	return string(b), err
}

func (l Lesson) TestPattern() string { return fmt.Sprintf("^TestLesson%02d_", l.ID) }
