import { QueryClient } from "@tanstack/react-query";
import { getBaseUrl } from "@/common/lib/url";
import { showErrorModal } from "@/common/lib/globalErrorModal";
import { ErrorCodes, errorCodeOf } from "@/common/types/errorCodes";
import { ApiError, ConnectionLostError, ServerError } from "@/api/types";
import { apiLogger } from "./logger";

/**
 * Whether a failed query is sent again: once after a server error. A dropped
 * connection is the API client's to carry, and a refusal stays one.
 */
export function retryQuery(failureCount: number, error: unknown): boolean {
  return error instanceof ServerError && failureCount < 1;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 1000 * 60 * 5, // 5 minutes
      // The API client holds calls while the connection is gone. TanStack's
      // own pause would keep them from it, and the overlay from showing.
      networkMode: "always",
      // Prevent all stale queries from refetching simultaneously when the
      // browser regains connectivity (e.g. server restart). Queries will
      // still refetch on mount, window focus, and explicit invalidation.
      refetchOnReconnect: false,
      retryDelay: 1000,
      retry: retryQuery,
    },
    mutations: {
      networkMode: "always",
      // A repeated mutation is a new call to the server, which may run it twice.
      retry: false,
    },
  },
});

/** Fetches the queries again that were given up with the connection, once it is back. */
export function refetchLostQueries(client: QueryClient = queryClient): Promise<void> {
  return client.invalidateQueries({
    predicate: (query) => query.state.error instanceof ConnectionLostError,
  });
}

/** What happens once the user has dismissed the error. */
function afterDismiss(error: unknown, code: string): (() => void) | undefined {
  if (code === ErrorCodes.AUTH_WORKSHOP_INACTIVE) {
    return () => window.dispatchEvent(new CustomEvent("cgl:workshop_inactive"));
  }
  if (error instanceof ApiError && error.status === 401 && !error.code) {
    return () => {
      if (!window.location.pathname.startsWith("/auth/")) {
        window.location.href = `${getBaseUrl()}/auth/login`;
      }
    };
  }
  return undefined;
}

/** Logs a failed call and shows it in the error modal. */
export function handleApiError(error: unknown) {
  const code = errorCodeOf(error);
  apiLogger.error("API Error occurred", {
    code,
    status: error instanceof ApiError ? error.status : undefined,
    errorId: error instanceof ServerError ? error.id : undefined,
    name: error instanceof Error ? error.name : undefined,
    message: error instanceof Error ? error.message : String(error),
    stack: error instanceof Error ? error.stack : undefined,
    userAgent: window.navigator.userAgent,
    url: window.location.href,
  });
  showErrorModal({ code, onDismiss: afterDismiss(error, code) });
}
