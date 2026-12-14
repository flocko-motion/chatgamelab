import { useCallback } from "react";
import { useInvites, useRevokeInvite } from "@/api/hooks";
import type { InviteCardView } from "@/api/types";
import { INVITE_LIST_PRESETS, type InviteListPreset } from "../lib/inviteListPresets";

/**
 * An invite list, for InvitesList to render: one organisation's invites, or
 * with no organisation every invite (admins), and revoking one.
 */
export function useInvitesList(institutionId: string | undefined, preset: InviteListPreset) {
  const list = useInvites(institutionId, INVITE_LIST_PRESETS[preset].list);
  const revokeInvite = useRevokeInvite();

  /** A pending invite the caller may take back. */
  const canRevoke = useCallback(
    (invite: InviteCardView) => invite.status === "pending" && invite.mayRevoke,
    [],
  );

  /** What an empty list says: nothing matches the search, or no invites under the filter. */
  const emptyText = list.query.search.trim()
    ? "admin.invites.noResults"
    : list.query.filter === "pending"
      ? "admin.invites.emptyPending"
      : "admin.invites.empty";

  return {
    config: INVITE_LIST_PRESETS[preset],
    list,
    emptyText,
    canRevoke,
    revoke: (invite: InviteCardView) => revokeInvite.mutate(invite.id),
    revoking: revokeInvite.isPending,
  };
}
