import { useVersion } from "@/api/hooks";

/** Whether the server runs a version still in the making: a prerelease such as 2.0.0-dev.33, or a developer's own build. */
export function useIsTestVersion(): boolean {
  const { data } = useVersion();
  const version = data?.version ?? "";
  return version === "dev" || version.includes("-dev.");
}
