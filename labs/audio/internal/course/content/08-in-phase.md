# 8 · In-phase reinforcement

When identical waveforms are aligned and have unity gain, their sample
values reinforce at every instant. Predict the peak, RMS, and sample-peak
dBFS change for two amplitude-0.75 tones. Which stage crosses full scale?

Use MixAligned in exercises/07_mix.go.

  audiolab check 8
  audiolab mix in-phase --amplitude 0.75 --clip
  audiolab report

In the overlay, the two input curves coincide. Toggle either source to
inspect it. Compare raw sum with the optional clipped stage from your Phase 1
HardClip function. All WAVs in the report share the same playback gain.

Checkpoint: explain how you can tell that a raw sum exceeded full scale
before any clipping happened.

Optional reading: the phase and superposition sections of
https://digital-media-study.vercel.app/waves
