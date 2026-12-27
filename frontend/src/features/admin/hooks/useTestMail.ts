import { useState } from "react";
import { useSendTestMail } from "@/api/hooks";
import { useAuth } from "@/providers/AuthProvider";

const STEPS = ["connect", "encrypt", "login", "sender", "recipient", "message"] as const;

/** How the last test mail went: accepted for an address, or why it was not sent. */
export type TestMailResult =
  | { sentTo: string }
  /** The step that failed; undefined when the request itself did. */
  | { step?: (typeof STEPS)[number]; reason?: string };

/** The test mail that verifies the stored mail settings; to the admin's own address unless they name another. */
export function useTestMail() {
  const { backendUser } = useAuth();
  const mail = useSendTestMail();
  const [typed, setTyped] = useState<string | null>(null);
  const to = typed ?? backendUser?.email ?? "";

  const result = (): TestMailResult | null => {
    if (mail.isError) return {};
    if (!mail.data) return null;
    const failure = mail.data.failure;
    if (!failure) return { sentTo: mail.variables ?? "" };
    return { step: STEPS.find((step) => step === failure.step), reason: failure.reason };
  };

  return {
    to,
    setTo: setTyped,
    send: () => mail.mutate(to.trim()),
    sending: mail.isPending,
    result: result(),
    /** Forgets the last result, once the settings it is about change. */
    reset: mail.reset,
  };
}
