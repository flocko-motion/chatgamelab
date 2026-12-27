import type { GameField } from "@/api/types";
import type { GameFormFields } from "./gameUpdate";

/**
 * The editor's sections, one page each, in the order a game is designed:
 * its card in the gallery, its story, how it looks, how it sounds, and who
 * gets to play it. The genre is chosen once, before them, when a game is
 * made; deleting is an entry of its own, after them.
 */
export type EditorPage = "card" | "story" | "look" | "sound" | "sharing";

const ORDER: EditorPage[] = ["card", "story", "look", "sound", "sharing"];

/**
 * The sections the editor offers: Sound when the genre speaks (it has voices
 * to choose) or reads a voice style, Sharing once the game is saved.
 */
export function editorPages(saved: boolean, shows: (field: GameField) => boolean, speaks = false): EditorPage[] {
  return ORDER.filter((page) => {
    switch (page) {
      case "sound":
        return speaks || shows("voiceStyle");
      case "sharing":
        return saved;
      default:
        return true;
    }
  });
}

const filled = (s: string) => s.trim() !== "";

/** The longest game name. */
export const NAME_MAX = 70;

/** A field a section requires; a Duo's two characters count one by one. */
export type RequiredField =
  | "name"
  | "systemMessageScenario"
  | "secondCharacter"
  | "systemMessageGameStart"
  | "imageStyle";

/** A required field that will not do yet: its section, and what to do, as a translation key. */
export interface FieldProblem {
  page: EditorPage;
  field: RequiredField;
  textKey: string;
}

/**
 * What keeps the sections from being done, in the order of the editor. A
 * section without required fields (Sound, Sharing) never has a problem.
 */
export function fieldProblems(values: GameFormFields, shows: (field: GameField) => boolean): FieldProblem[] {
  const problems: FieldProblem[] = [];
  const wording = genreWording(values.genre);
  const require = (page: EditorPage, field: RequiredField, text: string) => {
    if (filled(text)) return;
    // A Duo's sentence on its characters names both.
    const said = field === "secondCharacter" ? "systemMessageScenario" : field;
    problems.push({ page, field, textKey: `games.editor.review.missing.${wording}.${said}` });
  };
  require("card", "name", values.name);
  if (values.name.trim().length > NAME_MAX) {
    problems.push({ page: "card", field: "name", textKey: "games.errors.nameTooLong" });
  }
  if (wording === "duo") {
    const [first, second] = splitDuo(values.systemMessageScenario);
    require("story", "systemMessageScenario", first);
    require("story", "secondCharacter", second);
  } else {
    require("story", "systemMessageScenario", values.systemMessageScenario);
  }
  require("story", "systemMessageGameStart", values.systemMessageGameStart);
  if (shows("imageStyle")) require("look", "imageStyle", values.imageStyle);
  return problems;
}

/** The section that holds a field of the game, as the review names it. */
export function pageOfField(field: string): EditorPage | null {
  switch (field) {
    case "name":
    case "description":
      return "card";
    case "systemMessageScenario":
    case "systemMessageGameStart":
    case "statusFields":
      return "story";
    case "imageStyle":
    case "theme":
      return "look";
    case "voiceStyle":
      return "sound";
    case "public":
      return "sharing";
  }
  return null;
}

/** The most game values the editor lets an author add; more brought along stay. */
export const STATUS_FIELDS_MAX = 5;

/**
 * The key segment of a genre's own wording: an Encounter talks of a
 * character, a Duo of two, an Adventure (and a genre without words of its
 * own) of a world.
 */
export function genreWording(genre: string): "adventure" | "encounter" | "duo" {
  if (genre === "npc") return "encounter";
  if (genre === "discussion") return "duo";
  return "adventure";
}

/**
 * The translation key under which a section's name and intro stand for a
 * genre: the story is the character in an Encounter and the two characters
 * in a Duo; every other section is named alike in every genre.
 */
export function pageTextKey(page: EditorPage, genre: string): string {
  const wording = genreWording(genre);
  if (page === "story" && wording !== "adventure") return `games.editor.pages.story.${wording}`;
  return `games.editor.pages.${page}`;
}

/**
 * The line that joins a Duo's two characters in the game's one scenario
 * field, as the engine splits it (genre.DuoSeparator).
 */
export const DUO_SEPARATOR = "\n\n=== second character ===\n\n";

/** A Duo's scenario as its two characters; one without the line is the first alone. */
export function splitDuo(scenario: string): [string, string] {
  // As joined, exactly, so what is being typed keeps its spaces and lines.
  const exact = scenario.indexOf(DUO_SEPARATOR);
  if (exact >= 0) return [scenario.slice(0, exact), scenario.slice(exact + DUO_SEPARATOR.length)];
  const marker = DUO_SEPARATOR.trim();
  const at = scenario.indexOf(marker);
  if (at < 0) return [scenario, ""];
  return [scenario.slice(0, at).trimEnd(), scenario.slice(at + marker.length).trimStart()];
}

/** The two characters as one scenario; without a second, the first alone. */
export function joinDuo(first: string, second: string): string {
  return second === "" ? first : first + DUO_SEPARATOR + second;
}

/**
 * A section's one line on the overview: what it holds, as written, or a
 * translation key when it is the editor's to say (nothing filled in yet, a
 * built-in voice, public or private).
 */
export function pageSummary(page: EditorPage, values: GameFormFields): { text: string } | { key: string } {
  const written = (text: string) => (text.trim() ? { text: text.trim() } : null);
  switch (page) {
    case "card":
      return written([values.name.trim(), values.description.trim()].filter(Boolean).join(" — ")) ?? {
        key: "games.editor.pages.card.intro",
      };
    case "story": {
      // A Duo's two characters, side by side.
      const scenario =
        values.genre === "discussion"
          ? splitDuo(values.systemMessageScenario).filter((c) => c.trim()).join(" — ")
          : values.systemMessageScenario;
      return written(scenario) ?? { key: "games.editor.pages.story.intro" };
    }
    case "look":
      return written(values.imageStyle) ?? { key: "games.editor.pages.look.intro" };
    case "sound":
      return written(values.voiceStyle) ?? { key: "games.editor.sound.builtInVoice" };
    case "sharing":
      return { key: values.public ? "games.visibility.public" : "games.visibility.private" };
  }
}
