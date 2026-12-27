import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { handleApiError } from "@/config/queryClient";
import { api } from "../generated/api.gen";
import { queryKeys } from "../queryKeys";
import type {
  CreateFeedbackFormReq,
  FeedbackFormFilter,
  FeedbackFormSort,
  FeedbackFormView,
  MessageResp,
} from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";
import { useEntityList, type List, type ListPreset } from "../lists";

/** A filter of the feedback form list (the server's enum). */
export type FeedbackFormListFilter = FeedbackFormFilter;

/** An order of the feedback form list (the server's enum). */
export type FeedbackFormListSort = FeedbackFormSort;

/** The feedback forms the caller may see, as a list: their organisation's, or every one for an admin. */
export function useFeedbackForms<F extends string, O extends FeedbackFormListFilter = never>(
  preset: ListPreset<F, FeedbackFormListSort, O>,
): List<FeedbackFormView, F, FeedbackFormListSort, O> {
  return useEntityList<FeedbackFormView, F, FeedbackFormListSort, O>(preset, {
    key: (params) => [...queryKeys.feedbackForms, "list", { ...params }],
    fetch: (params) =>
      api.getApiFeedbackForms(params as Parameters<typeof api.getApiFeedbackForms>[0]).then((r) => r.data),
  });
}

/** Every feedback form the caller may pick from, by name; `filter` as in the list. */
export function useFeedbackFormChoice(filter?: FeedbackFormListFilter) {
  return useQuery<FeedbackFormView[], ApiError>({
    queryKey: [...queryKeys.feedbackForms, "choice", filter ?? null],
    queryFn: () =>
      api
        .getApiFeedbackForms({ filter: filter ? [filter] : undefined, sortBy: "name", sortDir: "asc" })
        .then((r) => r.data.items),
  });
}

/**
 * One feedback form as it is now, never from the cache: colleagues share
 * their forms, and responses come in while the list is open.
 */
export function useFeedbackForm(id: string | undefined) {
  return useQuery<FeedbackFormView, ApiError>({
    queryKey: queryKeys.feedbackForm(id ?? ""),
    queryFn: () => api.getApiFeedbackFormsId(id!).then((r) => r.data),
    enabled: !!id,
    staleTime: 0,
    gcTime: 0,
  });
}

/** The forms, and the responses, which name their form and are deleted with it. */
function refreshForms(queryClient: QueryClient) {
  queryClient.invalidateQueries({ queryKey: queryKeys.feedbackResponses });
  return queryClient.invalidateQueries({ queryKey: queryKeys.feedbackForms });
}

/** Creates a feedback form, or replaces what the one with `id` holds. */
export function useSaveFeedbackForm() {
  const queryClient = useQueryClient();
  return useMutation<FeedbackFormView, ApiError, { id?: string } & CreateFeedbackFormReq>({
    mutationFn: ({ id, ...form }) =>
      (id ? api.putApiFeedbackFormsId(id, form) : api.postApiFeedbackForms(form)).then((r) => r.data),
    onSuccess: () => refreshForms(queryClient),
    onError: handleApiError,
  });
}

/** Deletes a feedback form with its responses; the workshops and the site that used it use none. */
export function useDeleteFeedbackForm() {
  const queryClient = useQueryClient();
  return useMutation<MessageResp, ApiError, string>({
    mutationFn: (id) => api.deleteApiFeedbackFormsId(id).then((r) => r.data),
    onSuccess: () => {
      refreshForms(queryClient);
      queryClient.invalidateQueries({ queryKey: queryKeys.workshops });
      queryClient.invalidateQueries({ queryKey: ["workshop"] });
      queryClient.invalidateQueries({ queryKey: queryKeys.systemSettings });
    },
    onError: handleApiError,
  });
}

/** Sets the form a workshop's sessions give feedback with; null: none. */
export function useSetWorkshopFeedbackForm() {
  const queryClient = useQueryClient();
  return useMutation<unknown, ApiError, { workshopId: string; formId: string | null }>({
    scope: { id: "workshop-settings" },
    mutationFn: ({ workshopId, formId }) =>
      api.patchApiWorkshopsId(workshopId, { feedbackFormId: formId ?? "" }),
    onSuccess: (_, { workshopId }) => {
      queryClient.invalidateQueries({ queryKey: queryKeys.workshops });
      return queryClient.invalidateQueries({ queryKey: queryKeys.workshop(workshopId) });
    },
    onError: handleApiError,
  });
}
