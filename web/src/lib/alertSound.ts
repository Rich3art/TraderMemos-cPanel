export const ALERT_SOUNDS = ["thin", "chime", "alarm"] as const;

const NOTES: Record<string, number[]> = {
  thin: [1320],
  chime: [660, 880, 1100],
  alarm: [880, 440, 880, 440],
};

/** Synthesised, so there are no audio files to ship. */
export function playAlertSound(name: string, repeat: boolean) {
  const Ctx = typeof window === "undefined" ? undefined : window.AudioContext;
  if (!Ctx) return;
  const ctx = new Ctx();
  const notes = NOTES[name] ?? NOTES.thin!;
  const times = repeat ? 5 : 1;
  let at = ctx.currentTime;
  for (let r = 0; r < times; r++) {
    for (const frequency of notes) {
      const oscillator = ctx.createOscillator();
      const gain = ctx.createGain();
      oscillator.frequency.value = frequency;
      gain.gain.setValueAtTime(0.18, at);
      gain.gain.exponentialRampToValueAtTime(0.001, at + 0.22);
      oscillator.connect(gain).connect(ctx.destination);
      oscillator.start(at);
      oscillator.stop(at + 0.24);
      at += 0.25;
    }
    at += 0.4;
  }
  window.setTimeout(() => void ctx.close(), (at - ctx.currentTime) * 1000 + 200);
}
