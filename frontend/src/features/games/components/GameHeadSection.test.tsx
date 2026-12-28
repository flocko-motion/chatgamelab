import { StrictMode } from "react";
import { MantineProvider } from "@mantine/core";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import type { GenreInfo } from "@/api/types";
import { getErrorModalState } from "@/common/lib/globalErrorModal";
import { mayLoseChanges } from "@/common/lib/unsavedChanges";
import { queryClient } from "@/config/queryClient";
import { i18nReady } from "@/i18n";
import { answer, server } from "@/test/server";
import type { GameEditor } from "../hooks/useGameEditor";
import { loadHeadPreview } from "../lib/headPreview";
import { LookSection } from "./editor/EditorSections";
import { GameHeadSection } from "./GameHeadSection";

vi.mock("../lib/headPreview", () => ({ loadHeadPreview: vi.fn() }));

const PATH = "/api/games/g1/avatars/character";
const bytes = (text: string) => new TextEncoder().encode(text).buffer as ArrayBuffer;
const text = (head: ArrayBuffer) => new TextDecoder().decode(head);

/** The previews made, each with the head it shows. */
let previews: { head: string; talk: ReturnType<typeof vi.fn>; dispose: ReturnType<typeof vi.fn> }[];
const living = () => previews.filter((p) => p.dispose.mock.calls.length === 0).map((p) => p.head);

/** The game's head on the server; null for none. */
let stored: string | null;
const NO_CONTENT = () => new Response(null, { status: 204, headers: { "X-Schemaf-Version": "test" } });

beforeEach(async () => {
  cleanup();
  await i18nReady;
  queryClient.clear();
  server.reset();
  previews = [];
  stored = null;
  server.handle = () => {
    switch (server.calls.at(-1)!.method) {
      case "PUT":
        stored = "sent";
        return NO_CONTENT();
      case "DELETE":
        stored = null;
        return answer(200, { removed: true });
      default:
        return stored === null
          ? answer(404, { error: "no head", code: "not_found" })
          : new Response(bytes(stored), { headers: { "X-Schemaf-Version": "test" } });
    }
  };
  vi.mocked(loadHeadPreview).mockReset().mockResolvedValue({
    previewHead: async (place, head) => {
      if (text(head) === "no head") throw Object.assign(new Error("no head"), { name: "NotAHead" });
      if (text(head) === "no webgl") throw new Error("no webgl");
      const canvas = document.createElement("canvas");
      place.append(canvas);
      const preview = { head: text(head), talk: vi.fn(), dispose: vi.fn(() => canvas.remove()) };
      previews.push(preview);
      return preview;
    },
  });
});

function show(ui: React.ReactNode = <GameHeadSection gameId="g1" />) {
  return render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <MantineProvider>{ui}</MantineProvider>
      </QueryClientProvider>
    </StrictMode>,
  );
}

const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });
const noButton = (name: string) => expect(screen.queryByRole("button", { name })).toBeNull();
const sent = (method: string) => server.calls.filter((c) => c.method === method && c.path === PATH);
const pick = (content: string) =>
  act(async () => {
    const input = document.querySelector<HTMLInputElement>("input[type=file]")!;
    fireEvent.change(input, { target: { files: [new File([content], "troll.ply")] } });
  });

test("a game without a head: a file is seen first, and becomes the head once confirmed", async () => {
  show();
  await screen.findByRole("button", { name: "Choose a file" });
  expect(getErrorModalState()).toBeNull();
  noButton("Remove head");

  await pick("troll");
  await waitFor(() => expect(button("Use this head").disabled).toBe(false));
  expect(living()).toEqual(["troll"]);
  expect(screen.getByRole("img", { name: "Preview of the talking head" }).querySelectorAll("canvas")).toHaveLength(1);
  expect(sent("PUT")).toHaveLength(0);
  expect(mayLoseChanges()).toBe(true);

  fireEvent.click(button("Let it talk (no sound)"));
  expect(previews.at(-1)!.talk).toHaveBeenCalledTimes(1);

  fireEvent.click(button("Use this head"));
  await screen.findByRole("button", { name: "Remove head" });
  expect(sent("PUT")).toHaveLength(1);
  await waitFor(() => expect(living()).toEqual(["sent"]));
  expect(mayLoseChanges()).toBe(false);
});

test("cancelling goes back to the game's head, and closing lets every preview go", async () => {
  stored = "jack";
  const { unmount } = show();
  await waitFor(() => expect(living()).toEqual(["jack"]));
  await pick("troll");
  await waitFor(() => expect(living()).toEqual(["troll"]));
  fireEvent.click(button("Cancel"));
  await waitFor(() => expect(living()).toEqual(["jack"]));
  expect(sent("PUT")).toHaveLength(0);
  unmount();
  expect(living()).toEqual([]);
});

test("a preview that arrives after the section is gone is let go", async () => {
  stored = "jack";
  let arrive = () => {};
  const dispose = vi.fn();
  const previewHead = vi.fn(
    () => new Promise<{ talk(): void; dispose(): void }>((resolve) => (arrive = () => resolve({ talk() {}, dispose }))),
  );
  vi.mocked(loadHeadPreview).mockResolvedValue({ previewHead });
  const { unmount } = show();
  await waitFor(() => expect(previewHead).toHaveBeenCalled());
  unmount();
  await act(async () => arrive());
  expect(dispose).toHaveBeenCalledTimes(1);
});

test("a file that is no head says so and cannot be used", async () => {
  show();
  await screen.findByRole("button", { name: "Choose a file" });
  await pick("no head");
  await screen.findByText(/This file is not a head/);
  expect(button("Use this head").disabled).toBe(true);
  expect(mayLoseChanges()).toBe(false);
  await pick("troll");
  await waitFor(() => expect(button("Use this head").disabled).toBe(false));
  expect(screen.queryByText(/This file is not a head/)).toBeNull();
});

test("a preview that cannot run here does not keep a good file from being used", async () => {
  show();
  await screen.findByRole("button", { name: "Choose a file" });
  await pick("no webgl");
  await screen.findByText(/The preview can't be shown here/);
  expect(screen.queryByText(/This file is not a head/)).toBeNull();
  await waitFor(() => expect(button("Use this head").disabled).toBe(false));
  fireEvent.click(button("Use this head"));
  await screen.findByRole("button", { name: "Remove head" });
  expect(sent("PUT")).toHaveLength(1);
});

test("without the preview module a head can still be replaced and removed, and the server says what is none", async () => {
  stored = "jack";
  vi.mocked(loadHeadPreview).mockRejectedValue(new TypeError("Failed to fetch"));
  show();
  await screen.findByText(/The preview can't be shown here/);
  expect(button("Remove head").disabled).toBe(false);

  const up = server.handle;
  server.handle = () => answer(400, { error: "it has 3 bytes", code: "not_a_head" });
  await pick("odd");
  await waitFor(() => expect(button("Use this head").disabled).toBe(false));
  fireEvent.click(button("Use this head"));
  await screen.findByText(/This file is not a head/);
  expect(button("Use this head").disabled).toBe(true);
  expect(getErrorModalState()).toBeNull();

  server.handle = up;
  await pick("troll");
  await waitFor(() => expect(button("Use this head").disabled).toBe(false));
  fireEvent.click(button("Use this head"));
  await screen.findByRole("button", { name: "Remove head" });
  expect(sent("PUT")).toHaveLength(2);
});

test("removing asks first", async () => {
  stored = "jack";
  show();
  fireEvent.click(await screen.findByRole("button", { name: "Remove head" }));
  fireEvent.click(button("Keep it"));
  expect(sent("DELETE")).toHaveLength(0);

  fireEvent.click(button("Remove head"));
  fireEvent.click(screen.getAllByRole("button", { name: "Remove head" })[1]);
  await screen.findByRole("button", { name: "Choose a file" });
  expect(sent("DELETE")).toHaveLength(1);
  expect(living()).toEqual([]);
});

const half = (id: string, available: boolean, avatar?: boolean) => ({
  id,
  available,
  extras: avatar === undefined ? [] : [{ id: `${id}.avatar`, name: "avatar", available: avatar }],
});

interface Case {
  shown: boolean;
  may?: boolean;
  creating?: boolean;
  avatar?: boolean;
  live?: boolean;
  genre?: string;
}

test.each<[string, Case]>([
  ["shows for a character's genre with the avatar on", { shown: true }],
  ["not without the right", { shown: false, may: false }],
  ["not for a new game", { shown: false, creating: true }],
  ["not while the avatar is switched off", { shown: false, avatar: false }],
  ["not while the live half is switched off", { shown: false, live: false }],
  ["not for the form's genre without a talking head", { shown: false, genre: "adventure" }],
])("the section %s", async (_, { shown, may = true, creating = false, avatar = true, live = true, genre = "npc" }) => {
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
    game: { id: "g1", name: "Troll", mayEditAvatar: may },
  } as unknown as GameEditor;
  show(<LookSection editor={editor} shows={() => false} />);
  await act(async () => {});
  expect(!!screen.queryByText("Talking head")).toBe(shown);
});
