import type { GenreInfo } from "@/api/types";

/** The halves of a genre the site offers for new sessions, live first; none for a genre not known. */
export function offeredHalves(genre: GenreInfo | undefined): GenreInfo["subgenres"] {
  return genre?.subgenres.filter((half) => half.available) ?? [];
}
