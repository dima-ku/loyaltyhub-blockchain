import { useEffect, useRef, useState } from "react";

/** About how long each clip plays before the next one fades in (spec 001, Behavior 10). */
const CLIP_SECONDS = 4;
/** Matches the opacity transition of .hero-clip.is-current in Landing.css. */
const FADE_MS = 600;
const REDUCED_MOTION = "(prefers-reduced-motion: reduce)";

function useReducedMotion(): boolean {
  const [reduced, setReduced] = useState(() => matchMedia(REDUCED_MOTION).matches);
  useEffect(() => {
    const query = matchMedia(REDUCED_MOTION);
    const onChange = () => setReduced(query.matches);
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
  }, []);
  return reduced;
}

export interface HeroVideoProps {
  /** Clip URLs in play order; they loop. */
  clips: readonly string[];
  /** The still shown under reduced motion or when a clip fails to load. */
  poster?: string;
}

/**
 * The hero's background: the clips play in turn and cross-fade, with a dark scrim and a Pause
 * toggle. Two <video> elements take turns: one plays, the other holds the next clip, so only the
 * next clip preloads. Under reduced motion, or after any load error, it shows the poster only.
 */
export function HeroVideo({ clips, poster = "/video/poster.jpg" }: HeroVideoProps) {
  const reduced = useReducedMotion();
  const [failed, setFailed] = useState(false);
  const [index, setIndex] = useState(0);
  const [fading, setFading] = useState(false);
  const [paused, setPaused] = useState(false);
  const slotA = useRef<HTMLVideoElement>(null);
  const slotB = useRef<HTMLVideoElement>(null);
  const advancedFrom = useRef(-1);
  const still = reduced || failed || clips.length === 0;

  const currentSlot = index % 2;
  // The slot that is not playing holds the outgoing clip during the fade, then the next one.
  const clipIn = (slot: number) => {
    const at = slot === currentSlot ? index : fading ? index - 1 : index + 1;
    return clips[((at % clips.length) + clips.length) % clips.length];
  };

  const advance = () => {
    if (advancedFrom.current === index) return;
    advancedFrom.current = index;
    setIndex(index + 1);
    setFading(true);
  };

  // A clip can fail before React commits the hero (its error event then reaches no handler), so
  // check once after mount; later failures arrive through onError.
  useEffect(() => {
    if (still) return;
    if (slotA.current?.error || slotB.current?.error) setFailed(true);
  }, [still]);

  // A new current clip starts from its beginning.
  useEffect(() => {
    if (still) return;
    const video = (index % 2 === 0 ? slotA : slotB).current;
    if (video && video.currentTime > 0) video.currentTime = 0;
  }, [index, still]);

  // Play or pause the current clip.
  useEffect(() => {
    if (still) return;
    const video = (index % 2 === 0 ? slotA : slotB).current;
    if (!video) return;
    if (paused) {
      video.pause();
      return;
    }
    video.muted = true;
    video.play().catch((error: unknown) => {
      // Autoplay refused: show the Play state instead of a frozen "playing" one.
      if (error instanceof DOMException && error.name === "NotAllowedError") setPaused(true);
    });
  }, [index, paused, still]);

  // After the cross-fade the outgoing clip stops and its slot loads the next clip.
  useEffect(() => {
    if (!fading) return;
    const timer = setTimeout(() => {
      (index % 2 === 0 ? slotB : slotA).current?.pause();
      setFading(false);
    }, FADE_MS);
    return () => clearTimeout(timer);
  }, [fading, index]);

  return (
    <div className="hero-media">
      {still ? (
        <img className="hero-still" src={poster} alt="" width={1280} height={720} />
      ) : (
        [0, 1].map((slot) => {
          const current = slot === currentSlot;
          return (
            <video
              key={slot}
              ref={slot === 0 ? slotA : slotB}
              className={
                current ? "hero-clip is-current" : fading ? "hero-clip is-outgoing" : "hero-clip"
              }
              src={clipIn(slot)}
              muted
              playsInline
              preload="auto"
              disablePictureInPicture
              aria-hidden="true"
              tabIndex={-1}
              onTimeUpdate={(event) => {
                if (current && event.currentTarget.currentTime >= CLIP_SECONDS) advance();
              }}
              onEnded={() => {
                if (current) advance();
              }}
              onError={() => setFailed(true)}
            />
          );
        })
      )}
      <div className="hero-scrim" />
      {!still && (
        // A toggle keeps its label; aria-pressed and the filled style show that the video is paused.
        <button
          type="button"
          className="btn btn-small hero-pause"
          aria-pressed={paused}
          onClick={() => setPaused((value) => !value)}
        >
          <svg viewBox="0 0 16 16" width="16" height="16" aria-hidden="true">
            <path d="M3.5 2.5h3v11h-3zM9.5 2.5h3v11h-3z" fill="currentColor" />
          </svg>
          Pause video
        </button>
      )}
    </div>
  );
}
