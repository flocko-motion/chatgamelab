/** Where the engine is mounted: in-process under the API, on the page's origin. */
export function engineRoot(): URL {
  return new URL("/api/engine/", window.location.origin);
}
