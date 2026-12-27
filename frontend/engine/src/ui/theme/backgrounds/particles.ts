/**
 * The tsParticles backgrounds. Loaded only through a dynamic import, so the
 * page fetches tsParticles only when a theme shows one of these.
 */
import { tsParticles, type Container, type Engine, type ISourceOptions } from "@tsparticles/engine";
import { loadBasic } from "@tsparticles/basic";
import { loadShadowEffect } from "@tsparticles/effect-shadow";
import { loadParticlesLinksInteraction } from "@tsparticles/interaction-particles-links";
import { loadEmittersPlugin } from "@tsparticles/plugin-emitters";
import { loadEmittersShapeSquare } from "@tsparticles/plugin-emitters-shape-square";
import { loadInteractivityPlugin } from "@tsparticles/plugin-interactivity";
import { loadPolygonShape } from "@tsparticles/shape-polygon";
import { loadSquareShape } from "@tsparticles/shape-square";
import { loadStarShape } from "@tsparticles/shape-star";
import { loadTextShape } from "@tsparticles/shape-text";
import { loadLifeUpdater } from "@tsparticles/updater-life";
import { loadRotateUpdater } from "@tsparticles/updater-rotate";
import { loadTiltUpdater } from "@tsparticles/updater-tilt";
import { loadTwinkleUpdater } from "@tsparticles/updater-twinkle";
import { loadWobbleUpdater } from "@tsparticles/updater-wobble";
import type { BackgroundAnimation } from "../types.js";

export type ParticleAnimation = Exclude<BackgroundAnimation, "none" | "matrixRain" | "waves" | "sun" | "tumbleweed">;

let ready: Promise<void> | null = null;
let mounted = 0;

/**
 * Exactly the plugins the configs below use. The platform's `loadFull` adds
 * only ones that no config enables.
 */
function prepare(engine: Engine): Promise<void> {
  ready ??= (async () => {
    await loadSquareShape(engine);
    await loadPolygonShape(engine);
    await loadStarShape(engine);
    await loadTextShape(engine);
    await loadRotateUpdater(engine);
    await loadLifeUpdater(engine);
    await loadTiltUpdater(engine);
    await loadTwinkleUpdater(engine);
    await loadWobbleUpdater(engine);
    await loadShadowEffect(engine);
    // The links and the emitters build on it, so it comes before them.
    await loadInteractivityPlugin(engine);
    await loadParticlesLinksInteraction(engine);
    await loadEmittersPlugin(engine);
    // The emitters' default shape; hyperspace scatters its births across it.
    await loadEmittersShapeSquare(engine);
    await loadBasic(engine);
  })();
  return ready;
}

/**
 * Starts the particle system for `animation` in `host`. Resolves to the
 * running container, or to nothing when `cancelled` turned true on the way.
 */
export async function startParticles(
  host: HTMLElement,
  animation: ParticleAnimation,
  cancelled: () => boolean,
): Promise<Container | undefined> {
  await prepare(tsParticles);
  if (cancelled()) return undefined;
  const container = await tsParticles.load({
    id: `bg-particles-${++mounted}`,
    element: host,
    // Without hdr: false, a wide-gamut screen shows the colours more saturated than the theme's.
    options: { ...CONFIGS[animation], hdr: false },
  });
  if (cancelled()) {
    container?.destroy();
    return undefined;
  }
  return container;
}

const CONFIGS: Record<ParticleAnimation, ISourceOptions> = {
  stars: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 180, density: { enable: true } },
      paint: { color: { value: ["#ffffff", "#f8fafc", "#e2e8f0", "#f1f5f9"] } },
      shape: { type: "circle" },
      opacity: {
        value: { min: 0.2, max: 0.9 },
        animation: { enable: true, speed: 0.8, sync: false },
      },
      size: {
        value: { min: 0.5, max: 2.5 },
        animation: {
          enable: true,
          speed: 1,
          sync: false,
          startValue: "random",
        },
      },
    },
    detectRetina: true,
  },

  bubbles: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 40, density: { enable: true } },
      paint: { color: { value: ["#67e8f9", "#a5f3fc", "#cffafe", "#22d3ee"] } },
      shape: { type: "circle" },
      opacity: { value: { min: 0.3, max: 0.7 } },
      size: { value: { min: 6, max: 16 } },
      move: {
        enable: true,
        speed: 1.5,
        direction: "top",
        random: true,
        straight: false,
        outModes: { default: "out", bottom: "out", top: "out" },
      },
    },
    detectRetina: true,
  },

  fireflies: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 35, density: { enable: true } },
      paint: { color: { value: ["#fef08a", "#fde047", "#facc15", "#fbbf24"] } },
      shape: { type: "circle" },
      opacity: {
        value: { min: 0.3, max: 0.9 },
        animation: { enable: true, speed: 2, sync: false },
      },
      size: { value: { min: 3, max: 7 } },
      move: {
        enable: true,
        speed: 1,
        direction: "none",
        random: true,
        straight: false,
        outModes: { default: "bounce" },
      },
    },
    detectRetina: true,
  },

  snow: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 100, density: { enable: true } },
      paint: { color: { value: ["#ffffff", "#f0f9ff", "#e0f2fe"] } },
      shape: { type: "circle" },
      opacity: { value: { min: 0.5, max: 0.9 } },
      size: { value: { min: 2, max: 6 } },
      move: {
        enable: true,
        speed: 1.5,
        direction: "bottom",
        straight: true,
        outModes: { default: "out" },
        gravity: {
          enable: false,
        },
      },
    },
    detectRetina: true,
  },

  bits: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 250, density: { enable: true } },
      paint: { color: { value: "#00ff00" } },
      shape: {
        type: "text",
        options: {
          text: {
            value: ["0", "1"],
            font: "monospace",
            style: "",
            weight: "400",
          },
        },
      },
      opacity: {
        value: { min: 0.1, max: 0.8 },
        animation: {
          enable: true,
          speed: 1,
          sync: false,
          startValue: "min",
          destroy: "none",
        },
      },
      size: { value: { min: 8, max: 14 } },
      move: {
        enable: true,
        speed: 1,
        direction: "bottom",
        random: false,
        straight: true,
        outModes: { default: "out" },
      },
    },
    detectRetina: true,
  },

  embers: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 45, density: { enable: true } },
      paint: { color: { value: ["#ea580c", "#f97316", "#fb923c", "#fed7aa"] } },
      shape: { type: "circle" },
      opacity: {
        value: { min: 0.2, max: 0.9 },
        animation: {
          enable: true,
          speed: 3,
          sync: false,
          startValue: "max",
          destroy: "none",
        },
      },
      size: { value: { min: 2, max: 6 } },
      move: {
        enable: true,
        speed: { min: 0.5, max: 1.5 },
        direction: "top",
        random: true,
        straight: false,
        outModes: { default: "out" },
      },
    },
    detectRetina: true,
  },

  hyperspace: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: {
        value: 200,
        density: {
          enable: true,
        },
      },
      paint: {
        color: {
          value: ["#ffffff", "#e0e7ff", "#c7d2fe", "#a5b4fc", "#818cf8"],
        },
      },
      shape: {
        type: "circle",
      },
      opacity: {
        value: { min: 0.3, max: 1 },
      },
      size: {
        value: {
          min: 1,
          max: 4,
        },
      },
      move: {
        enable: true,
        speed: {
          min: 2,
          max: 15,
        },
        direction: "outside",
        straight: true,
        outModes: {
          default: "destroy",
        },
      },
    },
    emitters: {
      position: {
        x: 50,
        y: 50,
      },
      size: {
        width: 100,
        height: 100,
      },
      rate: {
        quantity: 15,
        delay: 0.05,
      },
    },
    detectRetina: true,
  },

  sparkles: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 50, density: { enable: true } },
      paint: { color: { value: ["#10b981", "#34d399", "#6ee7b7", "#a7f3d0", "#d1fae5"] } },
      shape: { type: "star" },
      opacity: {
        value: { min: 0.3, max: 1 },
        animation: { enable: true, speed: 2, sync: false },
      },
      size: {
        value: { min: 3, max: 8 },
        animation: { enable: true, speed: 3, sync: false },
      },
      move: {
        enable: true,
        speed: 0.8,
        direction: "none",
        random: true,
        straight: false,
        outModes: { default: "bounce" },
      },
      rotate: {
        value: { min: 0, max: 360 },
        animation: { enable: true, speed: 5, sync: false },
      },
    },
    detectRetina: true,
  },

  hearts: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 25, density: { enable: true } },
      paint: { color: { value: ["#f43f5e", "#fb7185", "#fda4af", "#fecdd3"] } },
      shape: {
        type: "text",
        options: {
          text: {
            value: ["♥", "♡", "❤"],
            font: "serif",
            style: "",
            weight: "400",
          },
        },
      },
      opacity: {
        value: { min: 0.4, max: 0.9 },
        animation: { enable: true, speed: 1, sync: false },
      },
      size: { value: { min: 10, max: 20 } },
      move: {
        enable: true,
        speed: 1,
        direction: "top",
        random: true,
        straight: false,
        outModes: { default: "out" },
      },
      wobble: {
        enable: true,
        distance: 10,
        speed: 3,
      },
    },
    detectRetina: true,
  },

  glitch: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 80, density: { enable: true } },
      paint: { color: { value: ["#ff0000", "#00ff00", "#0000ff", "#ff00ff", "#00ffff"] } },
      shape: { type: "square" },
      opacity: {
        value: { min: 0.2, max: 0.8 },
        animation: { enable: true, speed: 8, sync: false },
      },
      size: { value: { min: 1, max: 15 } },
      move: {
        enable: true,
        speed: { min: 1, max: 5 },
        direction: "none",
        random: true,
        straight: true,
        outModes: { default: "out" },
      },
      twinkle: {
        particles: { enable: true, frequency: 0.2, opacity: 1 },
      },
    },
    detectRetina: true,
  },

  circuits: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 60, density: { enable: true } },
      paint: { color: { value: ["#06b6d4", "#22d3ee", "#67e8f9", "#a5f3fc"] } },
      shape: { type: "circle" },
      opacity: { value: { min: 0.4, max: 0.9 } },
      size: { value: { min: 2, max: 4 } },
      links: {
        enable: true,
        distance: 120,
        color: "#22d3ee",
        opacity: 0.5,
        width: 1,
      },
      move: {
        enable: true,
        speed: 1.5,
        direction: "none",
        random: false,
        straight: false,
        outModes: { default: "bounce" },
      },
    },
    detectRetina: true,
  },

  leaves: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 30, density: { enable: true } },
      paint: {
        color: {
          value: [
            "#16a34a",
            "#22c55e",
            "#4ade80",
            "#86efac",
            "#a16207",
            "#ca8a04",
          ],
        },
      },
      shape: {
        type: "text",
        options: {
          text: {
            value: ["🍃", "🍂", "🌿", "☘️"],
            font: "serif",
            style: "",
            weight: "400",
          },
        },
      },
      opacity: { value: { min: 0.6, max: 0.9 } },
      // tsParticles divides a text's size by its length, and an emoji's length is 2.
      size: { value: { min: 28, max: 40 } },
      move: {
        enable: true,
        speed: { min: 0.5, max: 1.5 },
        direction: "bottom-right",
        straight: true,
        outModes: { default: "out" },
      },
    },
    detectRetina: true,
  },

  geometric: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 40, density: { enable: true } },
      paint: {
        color: {
          value: [
            "#8b5cf6",
            "#a78bfa",
            "#c4b5fd",
            "#06b6d4",
            "#22d3ee",
            "#f472b6",
          ],
        },
      },
      shape: {
        type: ["triangle", "square", "polygon"],
        options: {
          polygon: { sides: 6 },
        },
      },
      opacity: {
        value: { min: 0.2, max: 0.6 },
        animation: { enable: true, speed: 1, sync: false },
      },
      size: {
        value: { min: 8, max: 25 },
        animation: { enable: true, speed: 2, sync: false },
      },
      move: {
        enable: true,
        speed: 0.8,
        direction: "none",
        random: true,
        straight: false,
        outModes: { default: "bounce" },
      },
      rotate: {
        value: { min: 0, max: 360 },
        animation: { enable: true, speed: 3, sync: false },
      },
    },
    detectRetina: true,
  },

  confetti: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 40, density: { enable: true } },
      paint: {
        color: {
          value: [
            "#f472b6",
            "#fb923c",
            "#facc15",
            "#4ade80",
            "#60a5fa",
            "#a78bfa",
            "#f87171",
          ],
        },
      },
      shape: {
        type: ["circle", "square", "triangle"],
      },
      opacity: { value: { min: 0.7, max: 1 } },
      size: { value: { min: 5, max: 12 } },
      move: {
        enable: true,
        speed: 1.5,
        direction: "bottom",
        straight: true,
        outModes: { default: "out" },
        gravity: {
          enable: false,
        },
      },
      rotate: {
        value: { min: 0, max: 360 },
        animation: { enable: true, speed: 5, sync: false },
      },
    },
    detectRetina: true,
  },

  confettiExplosion: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    emitters: [
      {
        position: { x: 20, y: 30 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 3 },
      },
      {
        position: { x: 75, y: 20 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 4.5 },
      },
      {
        position: { x: 50, y: 50 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 5.5 },
      },
      {
        position: { x: 35, y: 70 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 7 },
      },
      {
        position: { x: 85, y: 60 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 8.5 },
      },
      {
        position: { x: 10, y: 55 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 10 },
      },
      {
        position: { x: 60, y: 35 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 11.5 },
      },
      {
        position: { x: 40, y: 15 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 13 },
      },
      {
        position: { x: 90, y: 40 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 14.5 },
      },
      {
        position: { x: 25, y: 80 },
        rate: { quantity: 12, delay: 0.1 },
        size: { width: 5, height: 5 },
        life: { count: 0, duration: 0.15, delay: 16 },
      },
    ],
    particles: {
      number: { value: 0 },
      paint: {
        color: {
          value: [
            "#f472b6",
            "#fb923c",
            "#facc15",
            "#4ade80",
            "#60a5fa",
            "#a78bfa",
            "#f87171",
            "#e879f9",
            "#34d399",
          ],
        },
      },
      shape: {
        type: ["circle", "square", "triangle"],
      },
      opacity: {
        value: { min: 0.6, max: 1 },
        animation: {
          enable: true,
          speed: 0.5,
          sync: false,
          startValue: "max",
          destroy: "min",
        },
      },
      size: { value: { min: 4, max: 10 } },
      move: {
        enable: true,
        speed: { min: 8, max: 20 },
        direction: "none",
        random: true,
        straight: false,
        outModes: { default: "destroy" },
        gravity: {
          enable: true,
          acceleration: 5,
        },
      },
      rotate: {
        value: { min: 0, max: 360 },
        animation: { enable: true, speed: 15, sync: false },
      },
      tilt: {
        enable: true,
        value: { min: 0, max: 360 },
        animation: { enable: true, speed: 10, sync: false },
      },
      life: {
        count: 1,
        duration: { value: { min: 2, max: 4 } },
      },
    },
    detectRetina: true,
  },
  glowworm: {
    fullScreen: false,
    background: { color: { value: "transparent" } },
    fpsLimit: 60,
    particles: {
      number: { value: 60, density: { enable: true } },
      paint: { color: { value: ["#4ade80", "#86efac", "#22c55e", "#bbf7d0"] } },
      shape: { type: "circle" },
      opacity: {
        value: { min: 0.15, max: 0.9 },
        animation: {
          enable: true,
          speed: 0.8,
          sync: false,
          startValue: "random",
        },
      },
      size: {
        value: { min: 2, max: 7 },
        animation: {
          enable: true,
          speed: 1,
          sync: false,
          startValue: "random",
        },
      },
      move: {
        enable: true,
        speed: 0.4,
        direction: "none",
        random: true,
        straight: false,
        outModes: { default: "bounce" },
      },
      effect: {
        type: "shadow",
        options: {
          shadow: { color: { value: "#4ade80" }, blur: 10 },
        },
      },
    },
    detectRetina: true,
  },
};
