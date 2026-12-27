import { useCallback, useEffect, useState, useSyncExternalStore } from "react";
import { refetchLostQueries } from "@/config/queryClient";
import { connection, type ConnectionState } from "../generated/connection.gen";

// How long a check counts as running: the client doesn't say when one failed (schemaf#132).
const CHECK_MS = 2000;

export interface ServerConnection {
  readonly state: ConnectionState;
  /** A check the user asked for is running. */
  readonly checking: boolean;
  /** The last check the user asked for found the server still away. */
  readonly checkFailed: boolean;
  /** Checks at once whether the server answers again. */
  retry(): void;
}

/**
 * The connection to the server. While it is not `online`, the API client
 * holds every call and checks by itself; once it is back, the held calls
 * complete, and queries given up meanwhile are fetched again. Use it once,
 * at the app's root.
 */
export function useConnection(): ServerConnection {
  const state = useSyncExternalStore(connection.subscribe, () => connection.state);
  const [check, setCheck] = useState<"none" | "running" | "failed">("none");

  useEffect(
    () =>
      connection.subscribe((next) => {
        if (next !== "online") return;
        setCheck("none");
        void refetchLostQueries();
      }),
    [],
  );

  useEffect(() => {
    if (check !== "running") return;
    const timer = setTimeout(() => setCheck("failed"), CHECK_MS);
    return () => clearTimeout(timer);
  }, [check]);

  const retry = useCallback(() => {
    setCheck("running");
    connection.retryNow();
  }, []);

  return { state, checking: check === "running", checkFailed: check === "failed", retry };
}
