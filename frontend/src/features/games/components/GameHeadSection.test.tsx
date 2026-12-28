import { MantineProvider } from "@mantine/core";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import type { GenreInfo } from "@/api/types";
import { loadHeadPreview } from "@/common/lib/headPreview";
import { queryClient } from "@/config/queryClient";
import { i18nReady } from "@/i18n";
import { answer, server } from "@/test/server";
import type { GameEditor } from "../hooks/useGameEditor";
import { LookSection } from "./editor/EditorSections";
import { GameHeadSection } from "./GameHeadSection";

vi.mock("@/common/lib/headPreview", () => ({ loadHeadPreview: vi.fn() }));

const bytes = (text: string) => new TextEncoder().encode(text).buffer as ArrayBuffer;
const text = (head: ArrayBuffer) => new TextDecoder().decode(head);

/** The heads that show, by their file. */
let showing: string[];
const talk = vi.fn();

/** The site's heads, and the one the game uses, on the server. */
let heads: string[];
let used: string | null;

beforeEach(async () => {
  cleanup();
  await i18nReady;
  queryClient.clear();
  server.reset();
  talk.mockClear();
  showing = [];
  heads = ["troll", "berta"];
  used = null;
  server.handle = () => {
    const { method, path } = server.calls.at(-1)!;
    if (path === "/api/avatars")
      return answer(200, { avatars: heads.map((id) => ({ id, name: `The ${id}`, modifiedAt: "2026-12-28T00:00:00Z" })) });
    const file = path.match(/^\/api\/avatars\/(\w+)\/head/);
    if (file) return new Response(bytes(file[1]), { headers: { "X-Schemaf-Version": "test" } });
    if (method === "PUT") used = "berta";
    if (method === "DELETE") used = null;
    return answer(200, { avatars: used ? { character: used } : {} });
  };
  vi.mocked(loadHeadPreview).mockReset().mockResolvedValue({
    previewHead: async (_, head) => {
      const shown = text(head);
      showing.push(shown);
      return { talk, picture: vi.fn(), dispose: () => void (showing = showing.filter((h) => h !== shown)) };
    },
  });
});

function show(ui: React.ReactNode = <GameHeadSection gameId="g1" mayEdit />) {
  return render(
    <QueryClientProvider client={queryClient}>
      <MantineProvider>{ui}</MantineProvider>
    </QueryClientProvider>,
  );
}

const choice = (name: string) => screen.getByRole<HTMLButtonElement>("radio", { name });
const isChosen = (name: string) => choice(name).getAttribute("aria-checked") === "true";
const sent = (method: string) =>
  server.calls.filter((c) => c.method === method && c.path === "/api/games/g1/avatars/character");

test("a game picks one of the site's heads, sees it, and takes it away again", async () => {
  show();
  await screen.findByRole("radio", { name: "The troll" });
  expect(isChosen("No head")).toBe(true);
  expect(showing).toEqual([]);

  fireEvent.click(choice("The berta"));
  await waitFor(() => expect(showing).toEqual(["berta"]));
  expect(sent("PUT")).toHaveLength(1);
  expect(isChosen("The berta")).toBe(true);
  const talking = screen.getByRole<HTMLButtonElement>("button", { name: "Let it talk (no sound)" });
  await waitFor(() => expect(talking.disabled).toBe(false));
  fireEvent.click(talking);
  expect(talk).toHaveBeenCalledTimes(1);

  await waitFor(() => expect(choice("No head").disabled).toBe(false));
  fireEvent.click(choice("No head"));
  await waitFor(() => expect(showing).toEqual([]));
  expect(sent("DELETE")).toHaveLength(1);
});

test("a choice the server refuses says why, and the old one stays", async () => {
  used = "troll";
  show();
  await waitFor(() => expect(showing).toEqual(["troll"]));
  const up = server.handle;
  server.handle = (...call) =>
    server.calls.at(-1)!.method === "PUT" ? answer(403, { error: "no", code: "forbidden" }) : up(...call);
  fireEvent.click(choice("The berta"));
  await screen.findByRole("alert");
  expect(isChosen("The troll")).toBe(true);
});

test("who may not edit the game sees its head but cannot change it", async () => {
  used = "troll";
  show(<GameHeadSection gameId="g1" mayEdit={false} />);
  await screen.findByRole("radio", { name: "The troll" });
  expect(isChosen("The troll")).toBe(true);
  expect(choice("The berta").disabled).toBe(true);
});

test("a site without heads says so", async () => {
  heads = [];
  show();
  await screen.findByText("This site has no heads yet.");
});

test("a preview that cannot run here leaves the choice working", async () => {
  used = "troll";
  vi.mocked(loadHeadPreview).mockRejectedValue(new TypeError("Failed to fetch"));
  show();
  await screen.findByText("The preview can't be shown here.");
  expect(choice("The berta").disabled).toBe(false);
});

const half = (id: string, available: boolean, avatar?: boolean) => ({
  id,
  available,
  extras: avatar === undefined ? [] : [{ id: `${id}.avatar`, name: "avatar", available: avatar }],
});

interface Case {
  shown: boolean;
  creating?: boolean;
  avatar?: boolean;
  live?: boolean;
  genre?: string;
}

test.each<[string, Case]>([
  ["shows for a character's genre with the avatar on", { shown: true }],
  ["not for a new game", { shown: false, creating: true }],
  ["not while the avatar is switched off", { shown: false, avatar: false }],
  ["not while the live half is switched off", { shown: false, live: false }],
  ["not for the form's genre without a talking head", { shown: false, genre: "adventure" }],
])("the section %s", async (_, { shown, creating = false, avatar = true, live = true, genre = "npc" }) => {
  queryClient.setQueryData(["genres"], [
    { id: "npc", fields: [], subgenres: [half("npc-live", live, avatar), half("npc-rounds", true)], voiceSlots: [] },
    { id: "adventure", fields: [], subgenres: [half("adventure-rounds", true)], voiceSlots: [] },
  ] as unknown as GenreInfo[]);
  queryClient.setQueryData(["themes"], []);
  const editor = {
    values: { genre, imageStyle: "", theme: "" },
    set: () => {},
    rights: { card: true, content: true, settings: true },
    changed: () => false,
    fieldError: () => undefined,
    creating,
    game: { id: "g1", name: "Troll" },
  } as unknown as GameEditor;
  show(<LookSection editor={editor} shows={() => false} />);
  await act(async () => {});
  expect(!!screen.queryByText("Talking head")).toBe(shown);
});
