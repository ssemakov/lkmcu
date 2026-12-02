# 10 · A silent source joins

Predict whether a tone's peak or RMS should change when you register a
second source containing all zeros. What would dividing by the registered
source count do to the existing tone when the silent source joins?

Use MixAligned in exercises/07_mix.go.

  audiolab check 10
  audiolab mix single
  audiolab report
  audiolab mix silent
  audiolab report
  audiolab mix single --gains 0
  audiolab report

Registered counts the inputs. Non-silent counts original input buffers with
at least one nonzero sample over the run, before applying gains. Compare
an all-zero input with a nonzero input muted by gain zero. Think about
which count would be informative when choosing a gain-control policy later.

Checkpoint: record the registered count, non-silent count, and raw sum peak
and RMS for both the single-source and silent-source experiments.
