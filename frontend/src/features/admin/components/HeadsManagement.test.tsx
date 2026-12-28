import { MantineProvider } from "@mantine/core";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, expect, test, vi } from "vitest";
import { loadHeadPreview } from "@/common/lib/headPreview";
import { mayLoseChanges } from "@/common/lib/unsavedChanges";
import { queryClient } from "@/config/queryClient";
import { i18nReady } from "@/i18n";
import { answer, server } from "@/test/server";
import { HeadsManagement } from "./HeadsManagement";

vi.mock("@/common/lib/headPreview", () => ({ loadHeadPreview: vi.fn() }));

const text = (head: ArrayBuffer) => new TextDecoder().decode(head);
let heads: { id: string; name: string; modifiedAt: string; games: number }[];
const head = (id: string, name: string, games = 0) => ({ id, name, games, modifiedAt: "2026-12-28T00:00:00Z" });

beforeEach(async () => {
  cleanup();
  await i18nReady;
  queryClient.clear();
  server.reset();
  heads = [head("h1", "Troll", 2)];
  server.handle = () => {
    const { method, path } = server.calls.at(-1)!;
    if (path.includes("/head")) return new Response("troll", { headers: { "X-Schemaf-Version": "test" } });
    if (method === "POST") heads.push(head("h2", "Berta"));
    if (method === "PATCH") heads = [head("h1", "Bridge Troll", 2)];
    if (method === "DELETE") heads = [];
    return method === "GET" ? answer(200, { avatars: heads }) : answer(200, heads.at(-1) ?? { deleted: true });
  };
  vi.mocked(loadHeadPreview).mockReset().mockResolvedValue({
    previewHead: async (_, file) => {
      if (text(file) === "no head") throw Object.assign(new Error("no head"), { name: "NotAHead" });
      if (text(file) === "no webgl") throw new Error("no webgl");
      return { talk: vi.fn(), picture: async () => new Blob(["picture"]), dispose: vi.fn() };
    },
  });
});

const show = () =>
  render(
    <QueryClientProvider client={queryClient}>
      <MantineProvider>
        <HeadsManagement />
      </MantineProvider>
    </QueryClientProvider>,
  );
const button = (name: string) => screen.getByRole<HTMLButtonElement>("button", { name });
const sent = (method: string) => server.calls.filter((c) => c.method === method);
const pick = (content: string) =>
  act(async () => {
    const input = document.querySelector<HTMLInputElement>("input[type=file]")!;
    fireEvent.change(input, { target: { files: [new File([content], "berta.ply")] } });
  });
const name = (value: string) => fireEvent.change(screen.getByRole("textbox"), { target: { value } });

test("uploading takes a name and a file that shows", async () => {
  show();
  await screen.findByText("Troll");
  fireEvent.click(button("Upload head"));
  await screen.findByRole("textbox");
  await pick("berta");
  await waitFor(() => expect(button("Let it talk (no sound)").disabled).toBe(false));
  expect(screen.getByRole<HTMLInputElement>("textbox").value).toBe("Berta"); // after its file
  expect(mayLoseChanges()).toBe(true);
  name("");
  expect(button("Save").disabled).toBe(true);

  name("Berta");
  fireEvent.click(button("Save"));
  await screen.findByText("Berta");
  expect(sent("POST")).toHaveLength(1);
  await waitFor(() => expect(mayLoseChanges()).toBe(false));
});

test.each([
  ["no head", /This file is not a head/],
  ["no webgl", /Without the preview, the head can't be saved/],
])("a file with %s cannot be saved", async (content, why) => {
  show();
  fireEvent.click(await screen.findByRole("button", { name: "Upload head" }));
  await screen.findByRole("textbox");
  name("My head");
  await pick(content);
  await screen.findByText(why);
  expect(screen.getByRole<HTMLInputElement>("textbox").value).toBe("My head");
  expect(button("Save").disabled).toBe(true);
});

test("renaming needs no new file", async () => {
  show();
  fireEvent.click(await screen.findByRole("button", { name: "Edit: Troll" }));
  await screen.findByRole("textbox");
  expect(button("Save").disabled).toBe(true);
  name("Bridge Troll");
  fireEvent.click(button("Save"));
  await screen.findByText("Bridge Troll");
  expect(sent("PATCH")).toHaveLength(1);
});

test("deleting says how many games use the head, and asks first", async () => {
  show();
  fireEvent.click(await screen.findByRole("button", { name: "Delete: Troll" }));
  await screen.findByText(/Remove this head\?/);
  expect(screen.getAllByText("Games using it: 2")).toHaveLength(2);
  expect(sent("DELETE")).toHaveLength(0);
  fireEvent.click(button("Remove head"));
  await screen.findByText("This site has no heads yet.");
  expect(sent("DELETE")).toHaveLength(1);
});
