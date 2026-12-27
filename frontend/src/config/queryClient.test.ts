import { beforeEach, expect, test, vi } from "vitest";
import { QueryClient, QueryObserver } from "@tanstack/react-query";
import { api } from "@/api/client";
import { ApiError, ConnectionLostError, ServerError } from "@/api/types";
import { translateError } from "@/common/lib/errorHelpers";
import { dismissErrorModal, getErrorModalState } from "@/common/lib/globalErrorModal";
import { problemFromError } from "@/common/lib/playability";
import { errorCodeOf, extractRawErrorCode } from "@/common/types/errorCodes";
import { i18nReady } from "@/i18n";
import { answer, server } from "@/test/server";
import { handleApiError, queryClient, refetchLostQueries, retryQuery } from "./queryClient";

const lost = new ConnectionLostError("GET /api/games: gave up");

beforeEach(async () => {
  await i18nReady;
  server.reset();
  queryClient.clear();
  dismissErrorModal();
});

test.each([
  ["a code with a text of its own", new ApiError(409, "duplicate_name", "taken"), "duplicate_name"],
  ["a server error with a known code", new ServerError(500, "ai_error", "", ""), "ai_error"],
  ["a server error", new ServerError(500, "internal", "", "e1"), "server_error"],
  ["a server error that says only error", new ServerError(500, "error", "", ""), "server_error"],
  ["an unknown code", new ApiError(409, "last_head", ""), "last_head"],
  ["a refusal without a code", new ApiError(404, "", "Not Found"), "not_found"],
  ["a call given up", lost, "network_error"],
  ["a bug", new TypeError("Failed to fetch"), "error"],
])("%s", (_, error, code) => {
  expect(errorCodeOf(error)).toBe(code);
  handleApiError(error);
  expect(getErrorModalState()?.code).toBe(code);
  expect(getErrorModalState()?.message).toBeUndefined();
});

test("a server error and a refusal read as their own texts", async () => {
  server.handle = () => answer(500, { error: "internal error", code: "internal", id: "e1" });
  const failed = await api.getApiUsersMe().catch((e: unknown) => e);
  expect(translateError(failed).message).toBe("Server error. Please try again later.");

  server.handle = () => answer(409, { error: "taken", code: "duplicate_name" });
  const refused = await api.getApiUsersMe().catch((e: unknown) => e);
  expect(extractRawErrorCode(refused)).toBe("duplicate_name");
  expect(translateError(refused).message).toMatch(/already in use/);
});

test("a refused game says why, and only a missing answer is offline", () => {
  expect(problemFromError(new ApiError(403, "denied", ""))).toBe("denied");
  expect(problemFromError(new ServerError(502, "unreachable", "", ""))).toBe("unreachable");
  expect(problemFromError(lost)).toBe("offline");
});

test("queries retry only a server error, once; mutations never", async () => {
  expect(retryQuery(0, lost)).toBe(false);
  expect(retryQuery(0, new ApiError(404, "not_found", ""))).toBe(false);
  expect(retryQuery(0, new ServerError(500, "", "", ""))).toBe(true);
  expect(retryQuery(1, new ServerError(500, "", "", ""))).toBe(false);

  const fails = vi.fn(() => Promise.reject(new ServerError(500, "", "", "")));
  await queryClient.getMutationCache().build(queryClient, { mutationFn: fails }).execute(undefined).catch(() => {});
  expect(fails).toHaveBeenCalledTimes(1);
});

test("once the connection is back, only the queries lost with it are fetched again", async () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const shown = async (key: string, error: Error) => {
    const queryFn = vi.fn(() => Promise.reject(error));
    new QueryObserver(client, { queryKey: [key], queryFn }).subscribe(() => {});
    await vi.waitFor(() => expect(client.getQueryState([key])?.status).toBe("error"));
    return queryFn;
  };
  const lostQuery = await shown("lost", lost);
  const refusedQuery = await shown("refused", new ApiError(403, "forbidden", ""));
  await refetchLostQueries(client);
  expect(lostQuery).toHaveBeenCalledTimes(2);
  expect(refusedQuery).toHaveBeenCalledTimes(1);
});
