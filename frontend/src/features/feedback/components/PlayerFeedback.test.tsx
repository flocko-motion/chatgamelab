import { MantineProvider } from "@mantine/core";
import { QueryClientProvider } from "@tanstack/react-query";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { queryClient } from "@/config/queryClient";
import { i18nReady } from "@/i18n";
import { answer, server } from "@/test/server";
import { PlayerFeedback } from "./PlayerFeedback";

vi.mock("@tanstack/react-router", async (original) => ({
  ...(await original<object>()),
  useBlocker: () => ({ proceed: undefined }),
}));
vi.mock("@/providers/AuthProvider", () => ({ useAuth: () => ({ isLoading: false }) }));

const MINUTE = 60_000;
const TITLE = "Got a minute for feedback?";
const onChange = vi.fn();
let version: string;

beforeEach(async () => {
  await i18nReady;
  queryClient.clear();
  server.reset();
  localStorage.clear();
  version = "2.0.0-dev.33";
  server.handle = (path) =>
    path === "/api/version"
      ? answer(200, { version })
      : answer(200, {
          form: { id: "f1", name: "Form", timerMinutes: 2, leaveTrigger: false, questions: [] },
          privacyNote: "",
          consentText: "",
        });
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

const wait = (minutes: number) => act(() => vi.advanceTimersByTimeAsync(minutes * MINUTE + 1000));
const press = async (name: string) => {
  fireEvent.click(screen.getByRole("button", { name }));
  await act(() => vi.advanceTimersByTimeAsync(1000));
};
const asks = () => screen.queryByText(TITLE) !== null;
const formIsOpen = () => screen.queryByRole("button", { name: "Save feedback" }) !== null;
const holds = () => onChange.mock.lastCall?.[0]?.opened;

async function play() {
  render(
    <QueryClientProvider client={queryClient}>
      <MantineProvider env="test">
        <PlayerFeedback sessionId="s1" speaking={false} onChange={onChange} />
      </MantineProvider>
    </QueryClientProvider>,
  );
  await act(() => vi.advanceTimersByTimeAsync(1000));
}

test("the timer asks first, and only a yes opens the form", async () => {
  await play();
  expect(asks()).toBe(false);
  await wait(2);
  expect(asks()).toBe(true);
  expect(formIsOpen()).toBe(false);
  expect(holds()).toBe(true);
  await press("Yes, now");
  expect(asks()).toBe(false);
  expect(formIsOpen()).toBe(true);
  // The form put away without saving: the question comes back later.
  await press("Cancel");
  expect(formIsOpen()).toBe(false);
  expect(holds()).toBe(false);
  await wait(4);
  expect(asks()).toBe(false);
  await wait(1);
  expect(asks()).toBe(true);
});

test("later asks again after the minutes chosen, a click away after five", async () => {
  await play();
  await wait(2);
  await press("in 10 min");
  expect(holds()).toBe(false);
  await wait(9);
  expect(asks()).toBe(false);
  await wait(1);
  expect(asks()).toBe(true);
  await press("Close");
  expect(asks()).toBe(false);
  await wait(4);
  expect(asks()).toBe(false);
  await wait(1);
  expect(asks()).toBe(true);
});

test("“Don't ask again” holds for the session", async () => {
  await play();
  await wait(2);
  await press("Don't ask again");
  await wait(60);
  expect(asks()).toBe(false);
  expect(holds()).toBe(false);
});

test("only a test version says that it is one", async () => {
  await play();
  await wait(2);
  expect(screen.queryByText(/This is a test version/)).not.toBeNull();
  cleanup();
  queryClient.clear();
  version = "2.0.0";
  await play();
  await wait(2);
  expect(asks()).toBe(true);
  expect(screen.queryByText(/This is a test version/)).toBeNull();
});
