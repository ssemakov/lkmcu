# 7 · One source and an empty mix

In Phase 2 every source is already on the same 48 kHz mono PCM grid.
Index i in each source represents the same instant as index i in the
output. One render block is 960 samples. The test fixtures also use short
slices so you can work through the arithmetic by hand.

Predict what happens to [0.5, -0.25, 1] with gain 0.25. What should the
mixer write if the destination held yesterday's mix and there are zero
sources this time? What should happen if a source is one sample short?

Implement MixAligned in exercises/07_mix.go. Its destination is caller
owned and separate from the sources. Reject all length mismatches before
writing to it. On success, replace every destination sample with its new
weighted sum. Preserve the source samples and gains.

  audiolab check 7
  audiolab mix empty
  audiolab mix single --gains 0.25
  audiolab report

The tone uses your Phase 1 Sine function. The experiment passes 960 samples
at a time to MixAligned. The report compares the original input and the raw
sum. Inspect a nonzero sample and verify the ratio.

Checkpoint: describe what a render tick should write when there are no
registered sources.
