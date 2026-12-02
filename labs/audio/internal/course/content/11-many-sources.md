# 11 · Different signals and worst case

Predict peak and RMS growth for four identical tones, four distinct tones,
and four equal-level noise sources, all at unity gain. Which predictions
are exact, and which depend on how the samples line up?

Use MixAligned in exercises/07_mix.go.

  audiolab check 11
  audiolab mix tones --sources 4
  audiolab report
  audiolab mix noise --sources 4 --seed 1
  audiolab report
  audiolab mix worst --sources 4 --clip
  audiolab report

Distinct tones occupy different frequencies. With equal-level uncorrelated
inputs, mean squares add on average, so four sources give roughly twice the
RMS of one. Try another seed or duration and compare. With four identical
full-scale tones whose peaks coincide, both peak and RMS grow by four.
Compare the raw and hard-clipped WAVs at their shared listening gain.

Checkpoint: record source count, input and raw sum metrics, over-range
count, and what you heard. Explain why typical RMS growth alone cannot
set a safe output ceiling.
