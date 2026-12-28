/**
 * A server for the web app's tests, in place of fetch: it answers, or it is
 * away the ways a real one is.
 */
type Way = "up" | "network off" | "backend stopped";

/** An answer of the app's own; schemaf's server sets the version on each. */
export function answer(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", "X-Schemaf-Version": "test" },
  });
}

export const server = {
  way: "up" as Way,
  /** The calls that reached the app, the checks of the connection left out. */
  calls: [] as { method: string; path: string; key: string | null }[],
  /** What the app answers a call with. */
  handle: (() => answer(200, {})) as (path: string) => Response,
  /** Breaks the connection after the next call has reached the app. */
  dropNextAnswer: false,
  reset() {
    this.way = "up";
    this.calls = [];
    this.handle = () => answer(200, {});
    this.dropNextAnswer = false;
  },
};

// What Safari says; the wording differs per browser.
const networkError = () => new TypeError("Load failed");

globalThis.fetch = async (input, init) => {
  const url = input instanceof Request ? input.url : String(input);
  const { pathname } = new URL(url, window.location.href);
  if (server.way === "network off") throw networkError();
  if (server.way === "backend stopped") return new Response("Bad Gateway", { status: 502 });
  if (pathname === "/api/config") return answer(200, {});
  server.calls.push({
    method: init?.method ?? "GET",
    path: pathname,
    key: new Headers(init?.headers).get("Idempotency-Key"),
  });
  const response = server.handle(pathname);
  if (server.dropNextAnswer) {
    server.dropNextAnswer = false;
    server.way = "network off";
    throw networkError();
  }
  return response;
};

// Node's Request takes only whole URLs; a browser's takes the page's as base.
globalThis.Request = class extends Request {
  constructor(input: RequestInfo | URL, init?: RequestInit) {
    super(input instanceof Request ? input : new URL(input, window.location.href), init);
  }
};

// jsdom lays nothing out: Mantine asks for the screen, and gets a wide one.
window.matchMedia ??= (query) =>
  ({
    matches: false,
    media: query,
    addEventListener: () => {},
    removeEventListener: () => {},
    addListener: () => {},
    removeListener: () => {},
  }) as unknown as MediaQueryList;

// Nor does it watch sizes, which Mantine's lists do.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};
