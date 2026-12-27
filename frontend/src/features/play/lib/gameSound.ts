/** Where the playback-engine finds the context, on this window (its ui/audio.ts). */
const HANDED = "cglGameSound";

type Host = Record<string, AudioContext | undefined>;

/**
 * Opens the sound for a game about to start. Called within the player's press
 * on Play: a browser lets sound start only with a touch, and an iPhone does
 * not count a touch here for the game's page in its iframe. The game's page
 * takes the context over and closes it when it goes.
 */
export function openGameSound(): void {
  const host = window as unknown as Host;
  void host[HANDED]?.close().catch(() => {});
  delete host[HANDED];
  try {
    const context = new AudioContext({ sampleRate: 24_000 });
    void context.resume().catch(() => {});
    host[HANDED] = context;
  } catch {
    // No sound here; the game's page tries by itself.
  }
}
