# Audio lab

A native Go lab for PCM and aligned mixing behind the N-source audio mixer in
[issue #9](https://github.com/ssemakov/lkmcu/issues/9).
This is a separate Go module with no third-party dependencies. Unfinished
exercises do not participate in the parent module's test run.

See [HANDOFF.md](HANDOFF.md) for the architecture and later phases.

## Phase 2 · Aligned mixing

From this directory, start with lesson 7 and implement `MixAligned` in
`exercises/07_mix.go`. The six lessons share this function. The checks start
failing at the stub and test different parts of the same contract.

```sh
./audiolab lesson 7
./audiolab check 7
./audiolab mix single --gains 0.25
./audiolab report
```

| Lesson | Experiment | What to compare |
| --- | --- | --- |
| 7 · One source and an empty mix | `mix single`, `mix empty` | Unity gain, custom gain, and silence |
| 8 · In-phase reinforcement | `mix in-phase --amplitude 0.75 --clip` | Source peak, raw sum above full scale, and clipped copy |
| 9 · Opposite polarity | `mix opposite` | Exact cancellation and the residual with `--gains 1,-0.5` |
| 10 · A silent source joins | `mix silent` | Source count and mix level relative to `mix single` |
| 11 · Different signals and worst case | `mix tones`, `mix noise`, `mix worst --clip` | Peak and RMS growth for different and identical sources |
| 12 · Your summing contract | `check 12`, `chat 12` | One render block, slice ownership, and range management |

Run `./audiolab mix --help` for all flags. In `tones`, `noise`, and `worst`,
use `--sources` to vary the count. Use `--gains` for a comma-separated
list with one linear gain per input. Noise is repeatable with `--seed`.
Mix experiments span 1 second by default and accept whole 20 ms blocks
up to 2 seconds. The sine scenarios use your Phase 1 `Sine` function.
`--clip` calls your Phase 1 `HardClip` on a copy of the raw sum.

The report shows the original inputs before gain, their weights, the raw
sum, and the optional clipped copy. A source counts as non-silent if its
original PCM contains a nonzero sample anywhere in the run. A zero gain
can mute a non-silent input. The report uses the same playback gain for all
WAVs and retains the original amplitudes in its plot and JSON.

Record your measurements and write the Phase 2 contract in
[notes/12-summing-contract.md](notes/12-summing-contract.md).

## Phase 1 · PCM

### Start

Install Go 1.25 or newer. From this directory:

```sh
./audiolab lessons
./audiolab lesson 1
# Edit exercises/01_time.go in your editor.
./audiolab check 1
```

The launcher rebuilds the binary through Go's build cache every time, so
experiments use your current code. You can also run
`go run ./cmd/audiolab lesson 1`. On Windows, use that form instead of the shell
launcher. Commands inside lessons use `audiolab` as shorthand for `./audiolab`.

Starter exercise bodies panic with `Unimplemented`. Replace those panics
with your work. A failed exercise check is expected until you implement it.

### The learning loop

1. Read a lesson and make its predictions before coding.
2. Implement its functions in `exercises/`.
3. Run `./audiolab check N`, or invoke ordinary Go tests directly:
   `go test ./exercises -run '^TestLesson01_' -count=1 -v`.
4. Run an experiment, inspect samples, and listen.
5. Record an observation and its implication for the mixer in
   `notes/observations.md` or with experiment flags.
6. Request a hint or paste a context packet into your existing chat when useful.

Aim for two sessions of 45–60 minutes. If stuck, use hint 1, then 2, then 3.
Hints reveal reasoning and pseudocode; they do not edit your code.

| Lesson | File | Work |
| --- | --- | --- |
| 1 · Samples and time | `exercises/01_time.go` | Duration to samples per channel; mono vs interleaved stereo |
| 2 · What samples represent | `exercises/02_signal.go` | Continuous sine generation from sample indices |
| 3 · Measuring a block | `exercises/03_levels.go` | Peak and RMS, including silence and impulses |
| 4 · Gain and dBFS | `exercises/04_gain.go` | Non-mutating gain and amplitude-to-dB conversion |
| 5 · Beyond full scale | `exercises/05_clip.go` | Non-mutating hard clipping as a distortion baseline |
| 6 · PCM contract | `exercises/06_contract.go` | Format values plus your paragraph in `notes/06-pcm-contract.md` |

`exercises/sandbox.go` is an optional open-ended signal generator. Try a pulse
train, DC plus a sine, or a signal that overloads briefly.

### Experiments and reports

You can inspect the supplied silence, impulse, and constant signals immediately:

```sh
./audiolab experiment impulse --duration 20ms --at 480 \
  --prediction "The impulse should appear at 10 ms"
./audiolab report
```

Peak, RMS, and dBFS show **Pending** until you implement those functions.
They have no reference fallbacks. Sine generation, an explicit gain stage,
hard clipping, and sandbox require their respective learner implementations.
Other panics or non-finite measurement results are labeled errors. Invalid
sample counts or NaN/Inf samples stop an experiment with an actionable error.

After the relevant lessons:

```sh
./audiolab experiment sine --frequency 1000 --amplitude 0.5
./audiolab experiment sine --frequency 440 --amplitude 0.5 --gain -1
./audiolab experiment sine --amplitude 0.5 --gain 3 --clip \
  --prediction "The gained samples exceed full scale" \
  --note "Compare the gained and clipped shapes at the same playback gain"
./audiolab report
```

The default duration is **one second** for listening, with an initial chart
window of **20 ms / 960 samples**. Duration must be a multiple of 20 ms, up to
10 seconds. Waveform controls select a block, sample offset, and 20/5/1 ms
window. Hover or use the keyboard-accessible sample cursor to inspect values.
Stage checkboxes let you compare overlays. Lines connect stored samples;
the chart does not perform analog reconstruction or measure true peaks.

Metrics cover the **whole generated signal**, independent of chart zoom.
Peak, RMS, and dBFS come from your functions. The runner separately counts
over-range samples and scans the data to choose safe listening attenuation;
those operations do not substitute answers for your metrics. The runner's
fixed 48 kHz / 960-sample preset is supplied scaffolding, independent of your
lesson 1 calculation and lesson 6 format.

Every run is a snapshot saved under ignored `work/runs/`:

- `report.html`: local viewer with embedded original samples; no server,
  internet connection, npm install, or external assets are needed.
- `data.json`: original float32 sample values, settings, predictions,
  observations, and measurement states. Negative-infinite dBFS is represented
  by a ready metric with a display value and no finite numeric value.
- `input.wav`, and optionally `gained.wav` and `clipped.wav`: mono PCM16
  **listening copies**. All stages in one report share the same labeled gain
  (at most 0.1, reduced further when needed). They are not independently
  normalized or silently clipped during export. The explicit `--clip` stage
  calls your HardClip function before listening attenuation.

Keep the report folder together, because audio and the JSON download are
neighboring files. Plots and metrics retain original amplitudes. Quantization
and attenuation in a listening WAV mean it is not a raw PCM export. Playback
of a nonzero constant can produce boundary clicks; it is not a steady tone.

```sh
./audiolab report --path                    # Print the latest report path
./audiolab report work/runs/OLDER/report.html
./audiolab hint 3                           # First hint only
./audiolab hint 3 2                         # Stronger hint
./audiolab check all                        # Check each lesson independently
./audiolab chat 3                           # Print context; nothing is sent
./audiolab chat 3 | pbcopy                  # Optional macOS clipboard handoff
```

Check logs are saved under `work/checks/`. Chat context includes the lesson,
current exercise code, latest check, latest experiment summary, and your
notes. Logs and reports may predate edits; they are labeled as snapshots.
The tool has no embedded LLM or API keys and does not contact a chat service.

## Completion and maintenance

Finish when you can explain 960 samples per block, predict simple gain and
level behavior, distinguish floating-point headroom from clipping, and defend
your PCM contract. Lesson 6's test checks fields; reviewing your paragraph
and reasoning is a human checkpoint.

For lab infrastructure checks, independent of unfinished exercises:

```sh
go test ./internal/... ./cmd/...
go vet ./...
```

`go test ./...` inside **this** module also runs the learner tests and is
expected to fail until you finish. The parent MCU module's `go test ./...`
does not descend into this module. After aligned mixing, Phase 3 will study
how to turn variable-length decoded chunks into fixed mixer blocks.
