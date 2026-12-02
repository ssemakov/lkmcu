# 12 · Your summing contract

The raw sum takes equally sized PCM slices for a single interval. Think
through two consecutive calls that reuse dst. Predict the output when
the first call has one source and the second has none. Where does the
mixer's output ceiling belong?

Review MixAligned in exercises/07_mix.go, then write one paragraph in
notes/12-summing-contract.md. State the input format, alignment, per-source
gain, destination and source ownership, behavior on a length mismatch,
and where output range management occurs.

  audiolab check 12
  audiolab check all
  audiolab chat 12

Checkpoint: defend the block-level summing contract using your experiments.
Phase 3 will ask how variable-length decoded chunks become contiguous
960-sample inputs for this function.
