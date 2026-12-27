import { MantineProvider, Modal } from "@mantine/core";
import { QueryClientProvider, useMutation } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { api, clientFetch } from "@/api/client";
import { queryClient } from "@/config/queryClient";
import { i18nReady } from "@/i18n";
import { getErrorModalState } from "@/common/lib/globalErrorModal";
import { answer, server } from "@/test/server";
import { ConnectionOverlay } from "./ConnectionOverlay";

const showModal = vi.fn(function (this: HTMLDialogElement) {
  this.open = true;
});

beforeEach(async () => {
  await i18nReady;
  // jsdom has no top layer: that the overlay is shown as a modal is what the
  // page can ask for, freezing the rest is the browser's part.
  HTMLDialogElement.prototype.showModal = showModal;
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
  showModal.mockClear();
  server.reset();
  vi.useFakeTimers();
});

afterEach(async () => {
  server.way = "up";
  await pass(15_000); // the client's own check finds the server, for the next test
  cleanup();
  queryClient.clear();
  vi.useRealTimers();
});

const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const overlay = () => document.querySelector("dialog")!;
const retryButton = () => screen.getByRole("button", { name: "Retry" });

function renderApp(page?: React.ReactNode) {
  return render(
    <QueryClientProvider client={queryClient}>
      <MantineProvider>
        <ConnectionOverlay />
        {page}
      </MantineProvider>
    </QueryClientProvider>,
  );
}

test("without network the overlay freezes the page, says unreachable, and closes by itself", async () => {
  renderApp(<input aria-label="title" />);
  fireEvent.change(screen.getByLabelText("title"), { target: { value: "My game" } });
  expect(overlay().open).toBe(false);

  server.way = "network off";
  void api.getApiUsersMe();
  void api.getApiPlatforms();
  await pass(0);

  expect(overlay().open).toBe(true);
  expect(showModal).toHaveBeenCalledTimes(1);
  expect(overlay().textContent).toContain("The server can't be reached. Check your internet connection.");
  expect(getErrorModalState()).toBeNull();

  server.way = "up";
  await pass(15_000);
  expect(overlay().open).toBe(false);
  expect((screen.getByLabelText("title") as HTMLInputElement).value).toBe("My game");
  expect(server.calls.map((call) => call.path).sort()).toEqual(["/api/platforms", "/api/users/me"]);
});

test("with the backend stopped behind the proxy the overlay says unavailable", async () => {
  renderApp();
  server.way = "backend stopped";
  void api.getApiUsersMe();
  await pass(0);
  expect(overlay().textContent).toContain("The server isn't responding right now.");
});

test("Retry shows that it checks, says when the server is still away, and closes when it is back", async () => {
  renderApp();
  server.way = "network off";
  void api.getApiUsersMe();
  await pass(0);

  fireEvent.click(retryButton());
  expect(retryButton().hasAttribute("data-loading")).toBe(true);
  await pass(2_000);
  expect(retryButton().hasAttribute("data-loading")).toBe(false);
  expect(overlay().textContent).toContain("The server still can't be reached.");

  server.way = "up";
  fireEvent.click(retryButton());
  await pass(0);
  expect(overlay().open).toBe(false);
});

test("Escape closes neither the overlay nor a modal behind it", async () => {
  const onClose = vi.fn();
  renderApp(
    <Modal opened onClose={onClose}>
      behind
    </Modal>,
  );
  server.way = "network off";
  void api.getApiUsersMe();
  await pass(0);

  expect(fireEvent.keyDown(document.body, { key: "Escape" })).toBe(false);
  expect(onClose).not.toHaveBeenCalled();
  expect(overlay().open).toBe(true);
});

test("a write whose answer got lost completes once, and the browser saying offline doesn't pause it", async () => {
  const created = vi.fn<(game: { id: string }) => void>();
  function Create() {
    const create = useMutation({
      mutationFn: () => clientFetch("/api/games/new", { method: "POST" }).then((r) => r.json() as Promise<{ id: string }>),
      onSuccess: (game) => created(game),
    });
    return <button onClick={() => create.mutate()}>create</button>;
  }
  renderApp(<Create />);
  window.dispatchEvent(new Event("offline"));
  server.handle = () => answer(200, { id: "g1" });
  server.dropNextAnswer = true;

  fireEvent.click(screen.getByText("create"));
  await pass(0);
  expect(overlay().open).toBe(true);
  expect(created).not.toHaveBeenCalled();

  server.way = "up";
  await pass(15_000);
  window.dispatchEvent(new Event("online"));
  expect(created).toHaveBeenCalledTimes(1);
  expect(created).toHaveBeenCalledWith({ id: "g1" });
  // Sent twice under one key, which the server runs once.
  expect(server.calls).toHaveLength(2);
  expect(server.calls[0].key).toBeTruthy();
  expect(server.calls[1].key).toBe(server.calls[0].key);
});
