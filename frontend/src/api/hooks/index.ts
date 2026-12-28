/**
 * Centralized API hooks for TanStack Query.
 *
 * All hooks are organized by domain and re-exported from this file.
 * Import from '@/api/hooks' to use any hook.
 */

// Re-export queryKeys for backwards compatibility
export { queryKeys } from "../queryKeys";

// API Keys
export {
  useApiKeys,
  useCreateApiKey,
  useCheckApiKey,
  useDeleteApiKey,
  useSetDefaultApiKey,
  useSetApiKeyBudget,
  useInstitutionApiKeys,
  useApiKeyGameShares,
  useShareApiKeyWithInstitution,
  useRemoveInstitutionApiKeyShare,
  useSetInstitutionFreeUseKey,
  useOrganisationApiKeys,
  useOwnApiKeys,
  type OwnApiKey,
  type OwnKeyListSort,
  type OwnKeysAndShares,
  platformFilter,
  type OrganisationKeyListSort,
} from "./useApiKeys";

// Usage
export { useUsage, type UsageQuery } from "./useUsage";
export { useUsageCounts, useUsagePeople, type UsageAreaQuery } from "./useUsageArea";

// Games
export {
  useGames,
  useGamePage,
  useGame,
  useCreateGame,
  useUpdateGame,
  useGameTemplate,
  useDeleteGame,
  useNewVoice,
  useReviewGame,
  usePickTheme,
  useVoiceSample,
  type VoiceSample,
  useExportGameFile,
  useImportGameCover,
  useSponsorGame,
  useRemoveGameSponsor,
  useAddFavorite,
  useRemoveFavorite,
  useApiKeyStatus,
  usePrivateShareStatus,
  useCreateGameShare,
  useRevokePrivateShare,
  useUpdateGameShare,
  useMakeGameCover,
  useCoverDrawing,
  useFetchGame,
  fetchGame,
  gameCoverUrl,
  type GameListFilter,
  genreFilter,
  type GameListSort,
  type GameListParams,
} from "./useGames";

// Sessions
export {
  useUserSessions,
  useSessionGame,
  useFetchGameSession,
  useGameSessionMap,
  useDeleteSession,
  type UseUserSessionsParams,
} from "./useSessions";

// Users
export {
  useCurrentUser,
  useUserStats,
  useOwnGuestCode,
  useUpdateUser,
  useSetLanguage,
  useSetTextPreference,
  useUsers,
  useDeleteUser,
  useSetUserRole,
  useRemoveUserRole,
  type UserListFilter,
  type UserListSort,
} from "./useUsers";

// System (platforms, settings, version)
export {
  usePlatforms,
  useGenres,
  useThemes,
  useSystemSettings,
  useUpdateSystemSettings,
  useSendTestMail,
  useSetSystemFreeUseKey,
  useVersion,
  useServerMode,
  type ServerMode,
  useSystemConstraints,
  useUpdates,
  useRequestUpgrade,
  upgradeRunning,
  upgradeHandled,
  checkRunning,
  checkHandled,
  checkMark,
  useCheckForUpdates,
  checkRefused,
} from "./useSystem";
export type { CheckMark, CheckRefused } from "./useSystem";

// The site's branding
export { useSite, useUpdateSiteBranding } from "./useSite";

// The engine's models and model table (admin)
export {
  useEngineModels,
  useAssignEngineModel,
  useSetEngineModelEntry,
  useProbeEngineModel,
  useResetEngineModels,
} from "./useEngineModels";

// Notifications
export {
  useNotifications,
  useAcknowledgeNotification,
  useAcknowledgeAllNotifications,
} from "./useNotifications";

// Invites
export {
  useRevokeInvite,
  useInvites,
  useCreateOrganisationInvite,
  useMyInvites,
  useAcceptInvite,
  useDeclineInvite,
  fetchInvite,
  acceptInvite,
  type InviteListFilter,
  type InviteListSort,
} from "./useInvites";

// Workshops
export {
  useWorkshop,
  useCreateWorkshop,
  useUpdateWorkshop,
  useDeleteWorkshop,
  useCreateWorkshopInvite,
  useSetWorkshopApiKey,
  useUpdateParticipant,
  useRemoveParticipant,
  useResetGuestToken,
  useCreateWorkshopEmailInvite,
  useWorkshopList,
  useParticipants,
  useGuestToken,
  usePublicWorkshop,
  usePublicWorkshopGameFile,
  type WorkshopListFilter,
  type WorkshopListSort,
  type ParticipantListSort,
} from "./useWorkshops";

// Feedback forms, and the one a workshop uses
export {
  useFeedbackForms,
  useFeedbackFormChoice,
  useFeedbackForm,
  useSaveFeedbackForm,
  useDeleteFeedbackForm,
  useSetWorkshopFeedbackForm,
  type FeedbackFormListFilter,
  type FeedbackFormListSort,
} from "./useFeedbackForms";

// Signing in and out, and who is calling (plain functions)
export {
  fetchCaller,
  registerAccount,
  checkName,
  signInGuest,
  signInWithAuth0,
  signInDev,
  signOut,
} from "./authentication";

// Workshop Events (SSE)
export { useWorkshopEvents } from "./useWorkshopEvents";

// Games Cache Updater (for SSE events)
export { useGamesCacheUpdater } from "./useGamesCacheUpdater";

// Active Workshop (Workshop Mode)
export { useSetActiveWorkshop } from "./useActiveWorkshop";

// Organisations registering themselves
export {
  useDeclaration,
  useOrganisationConsent,
  useConsentToDeclaration,
  useWithdrawConsent,
  useSetOrganisationSuspension,
  useRecentlyRegisteredInstitutions,
} from "./useOrganisationRegistration";

// Organisations and their members
export {
  useOrganisations,
  useMembers,
  useOrganisation,
  useCreateOrganisation,
  useUpdateOrganisation,
  useDeleteOrganisation,
  useRemoveMember,
  type OrganisationListFilter,
  type OrganisationListSort,
  type MemberListSort,
} from "./useOrganisations";

// An organisation's verified pages, which may frame its embedded games
export {
  useVerifiedPages,
  useCreateVerifiedPage,
  useUpdateVerifiedPage,
  useDeleteVerifiedPage,
  useAllVerifiedPages,
  useApproveVerifiedPage,
  type VerifiedPageListFilter,
  type VerifiedPageListSort,
  verifiedPageFieldError,
  type VerifiedPageField,
} from "./useVerifiedPages";

// A game's embed link on another website
export { useGameEmbed, useSetGameEmbed } from "./useGameEmbed";

// Playing: creating and opening engine sessions, what a share link offers
export {
  useCreateSession,
  useOpenSession,
  useFetchShareInfo,
  useShareInfo,
  shareCoverUrl,
  useFetchPlayOptions,
  useGamePlayOptions,
  type NewSession,
  type PlayTarget,
  type StartWishes,
  type TextChoice,
} from "./usePlay";

// Feedback a player gives in their session
export {
  useSessionFeedback,
  useSaveSessionFeedback,
  type SaveSessionFeedbackReq,
} from "./useSessionFeedback";

// Feedback: the responses players gave, to read, delete and download
export {
  useFeedbackResponses,
  useFeedbackResponseChoices,
  useFeedbackResponse,
  useCountFeedbackResponses,
  useDeleteFeedbackResponse,
  useDeleteFeedbackResponses,
  useExportFeedback,
  FEEDBACK_SNAPSHOTS_FILTER,
  feedbackFormFilter,
  feedbackWorkshopFilter,
  type FeedbackResponseListSort,
  type FeedbackSelection,
} from "./useFeedbackResponses";

// The connection to the server, and checking it again
export { useConnection, type ServerConnection } from "./useConnection";

export {
  useAvatars,
  useAvatarHead,
  useCreateAvatar,
  useUpdateAvatar,
  useDeleteAvatar,
  useGameAvatars,
  usePickGameAvatar,
  avatarPictureUrl,
  type Avatar,
} from "./useAvatars";
