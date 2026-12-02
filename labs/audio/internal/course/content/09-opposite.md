# 9 · Opposite polarity

Start with two identical tones. Give one gain +1 and the other gain -1.
Predict their sum and its dBFS. Now predict what remains if the second
gain is -0.5.

Use MixAligned in exercises/07_mix.go.

  audiolab check 9
  audiolab mix opposite
  audiolab report
  audiolab mix opposite --gains 1,-0.5
  audiolab report

The source curves and players show the input PCM before gains. Read the
gain next to each source. Inspect a nonzero input sample and use both
weights to predict the raw sum at that instant.

Checkpoint: explain how two non-silent sources can produce a silent
output. Record what changes under partial cancellation.
