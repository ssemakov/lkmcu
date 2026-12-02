package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/ssemakov/lkmcu/labs/audio/internal/lab"
)

const mixHelp = `Usage: audiolab mix SCENARIO [flags]

  empty        Zero sources
  single       One 1 kHz sine
  in-phase     Two identical 1 kHz sines, gains 1 and 1
  opposite     Two identical 1 kHz sines, gains 1 and -1
  silent       A 1 kHz sine and an all-zero source
  tones        Distinct sines (three by default)
  noise        Seeded noise (four sources by default)
  worst        Identical full-scale 1 kHz sines (four by default)

  --duration 1s      Whole 20 ms blocks, up to 2s
  --amplitude VALUE  Source amplitude, 0.5 by default or 1 for worst
  --sources N        Vary the count for tones/noise (2–8) or worst (1–8)
  --gains A,B,...    One linear gain per source in input order
  --seed 1           Noise seed
  --clip             Add a hard-clipped copy of the raw sum
  --prediction TEXT  Save your prediction
  --note TEXT        Save your observation
`

func mixExperiment(root string, args []string, out, errOut io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(out, mixHelp)
		if len(args) == 0 {
			return fmt.Errorf("choose a mix scenario")
		}
		return nil
	}
	c, err := lab.DefaultMix(args[0])
	if err != nil {
		return err
	}
	fs := flag.NewFlagSet("mix "+c.Scenario, flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.Usage = func() { fmt.Fprint(errOut, mixHelp) }
	fs.DurationVar(&c.Duration, "duration", c.Duration, "whole 20 ms blocks")
	fs.Float64Var(&c.Amplitude, "amplitude", c.Amplitude, "source amplitude")
	fs.IntVar(&c.Sources, "sources", c.Sources, "source count")
	gains := fs.String("gains", "", "comma-separated source gains")
	fs.Uint64Var(&c.Seed, "seed", c.Seed, "noise seed")
	fs.BoolVar(&c.Clip, "clip", false, "include hard-clipped comparison")
	fs.StringVar(&c.Prediction, "prediction", "", "prediction to save")
	fs.StringVar(&c.Note, "note", "", "observation to save")
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected mix arguments: %s", strings.Join(fs.Args(), " "))
	}
	if *gains != "" {
		for _, value := range strings.Split(*gains, ",") {
			gain, err := strconv.ParseFloat(strings.TrimSpace(value), 32)
			if err != nil {
				return fmt.Errorf("invalid source gain %q", value)
			}
			c.Gains = append(c.Gains, float32(gain))
		}
	}
	e, err := lab.BuildMix(c, lab.LearnerFunctions())
	if err != nil {
		return err
	}
	return saveExperiment(root, e, out)
}

func stageLabel(s lab.Stage) string {
	if s.SourceGain != nil {
		return fmt.Sprintf("%s ×%g", s.Name, *s.SourceGain)
	}
	return s.Name
}

func printMixSummary(out io.Writer, mix *lab.MixSummary) {
	fmt.Fprintf(out, "Registered sources: %d · Non-silent inputs before gain: %d\n", mix.Registered, mix.NonSilent)
	if mix.NoiseSeed != nil {
		fmt.Fprintf(out, "Noise seed: %d\n", *mix.NoiseSeed)
	}
}
