import { useMutation, useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { ErrorCodes, extractErrorCode } from "@/common/types/errorCodes";
import { handleApiError } from "@/config/queryClient";
import { api } from "../generated/api.gen";
import { clientFetch } from "../generated/connection.gen";
import { queryKeys } from "../queryKeys";
import type {
  FeedbackResponseChoicesView,
  FeedbackResponseDetailView,
  FeedbackResponsesDeletedResp,
  FeedbackResponseSort,
  FeedbackResponseView,
} from "../generated/api.gen";
import type { ApiError } from "../generated/connection.gen";
import { listParams, useEntityList, type List, type ListPreset } from "../lists";

/** An order of the response list (the server's enum). */
export type FeedbackResponseListSort = FeedbackResponseSort;

/** What a response list is narrowed to, as downloading and deleting all of it take it. */
export interface FeedbackSelection {
  filter?: string[];
  search?: string;
}

/** The server filters that narrow the responses to a form, to a workshop, or to the debug snapshots. */
export const feedbackFormFilter = (formId: string) => `form:${formId}`;
export const feedbackWorkshopFilter = (workshopId: string) => `workshop:${workshopId}`;
export const FEEDBACK_SNAPSHOTS_FILTER = "snapshots";

// A list's parameters come from presets typed by the server's enums; the
// server refuses what it does not know.
type FeedbackResponsesQuery = Parameters<typeof api.getApiFeedbackResponses>[0];

/**
 * The feedback responses the caller may see, as a list, and the selection its
 * filter and search make.
 */
export function useFeedbackResponses(
  preset: ListPreset<string, FeedbackResponseListSort, string>,
): {
  list: List<FeedbackResponseView, string, FeedbackResponseListSort, string>;
  selection: FeedbackSelection;
} {
  const list = useEntityList<FeedbackResponseView, string, FeedbackResponseListSort, string>(preset, {
    key: (params) => queryKeys.feedbackResponseList({ ...params }),
    fetch: (params) =>
      api.getApiFeedbackResponses(params as FeedbackResponsesQuery).then((r) => r.data),
  });
  const { filter, search } = listParams(list.query, preset);
  return { list, selection: { filter, search } };
}

/** The forms and workshops the caller's responses can be narrowed to, asked anew by each page. */
export function useFeedbackResponseChoices() {
  return useQuery<FeedbackResponseChoicesView, ApiError>({
    queryKey: queryKeys.feedbackResponseChoices,
    queryFn: () => api.getApiFeedbackResponsesChoices().then((r) => r.data),
    staleTime: 0,
  });
}

/** One response with its answers, and the session as text where it was shared. */
export function useFeedbackResponse(id: string) {
  return useQuery<FeedbackResponseDetailView, ApiError>({
    queryKey: queryKeys.feedbackResponse(id),
    queryFn: () => api.getApiFeedbackResponsesId(id).then((r) => r.data),
  });
}

export function useDeleteFeedbackResponse() {
  const queryClient = useQueryClient();
  return useMutation<FeedbackResponsesDeletedResp, ApiError, string>({
    mutationFn: (id) => api.deleteApiFeedbackResponsesId(id).then((r) => r.data),
    onSuccess: () => refreshResponses(queryClient),
    onError: handleApiError,
  });
}

/** The responses, and the forms, which show how many they have. */
function refreshResponses(queryClient: QueryClient) {
  queryClient.invalidateQueries({ queryKey: queryKeys.feedbackForms });
  return queryClient.invalidateQueries({ queryKey: queryKeys.feedbackResponses });
}

/** How many responses a selection holds right now. */
export function useCountFeedbackResponses() {
  return useMutation<number, ApiError, FeedbackSelection>({
    mutationFn: (selection) =>
      api.getApiFeedbackResponses({ ...selection, limit: 1 }).then((r) => r.data.total),
    onError: handleApiError,
  });
}

/**
 * Deletes every response of a selection, if they are still `count`; the
 * server refuses a selection without filter and search. Answers false, with
 * nothing deleted, when their number has changed.
 */
export function useDeleteFeedbackResponses() {
  const queryClient = useQueryClient();
  return useMutation<boolean, ApiError, { selection: FeedbackSelection; count: number }>({
    mutationFn: ({ selection, count }) =>
      api.deleteApiFeedbackResponses({ ...selection, count }).then(
        () => true,
        (error: unknown) => {
          if (extractErrorCode(error) === ErrorCodes.CONFLICT) return false;
          throw error;
        },
      ),
    onSuccess: () => refreshResponses(queryClient),
    onError: handleApiError,
  });
}

/** Every response of a selection as a zip. */
export function useExportFeedback() {
  return useMutation<Blob, ApiError, FeedbackSelection>({
    mutationFn: ({ filter = [], search }) => {
      const query = new URLSearchParams(filter.map((f) => ["filter", f]));
      if (search) query.set("search", search);
      return clientFetch(`/api/feedback/responses/zip?${query}`).then((r) => r.blob());
    },
    onError: handleApiError,
  });
}
