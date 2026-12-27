import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../generated/api.gen";
import { queryKeys } from "../queryKeys";
import type {
  SaveSessionFeedbackReq,
  SessionFeedbackView,
} from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";

export type { SaveSessionFeedbackReq };

/**
 * What the player of a session gives feedback with: the form that applies,
 * the texts beside it, and what they gave already. Asked once `ready`, as
 * the session is found by whoever is signed in.
 */
export function useSessionFeedback(sessionId: string, ready: boolean) {
  return useQuery<SessionFeedbackView, ApiError>({
    queryKey: queryKeys.sessionFeedback(sessionId),
    queryFn: () => api.getApiSessionsIdFeedback(sessionId).then((r) => r.data),
    enabled: ready,
    staleTime: 0,
  });
}

/** Saves the session's one response, replacing the one before. Its form shows what went wrong. */
export function useSaveSessionFeedback(sessionId: string) {
  const queryClient = useQueryClient();
  return useMutation<SessionFeedbackView, ApiError, SaveSessionFeedbackReq>({
    mutationFn: (feedback) =>
      api.putApiSessionsIdFeedback(sessionId, feedback).then((r) => r.data),
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.sessionFeedback(sessionId), saved);
      return queryClient.invalidateQueries({ queryKey: queryKeys.feedbackResponses });
    },
    // The form changed, or the feedback did: the next look is at what is there now.
    onError: () => queryClient.invalidateQueries({ queryKey: queryKeys.sessionFeedback(sessionId) }),
  });
}
