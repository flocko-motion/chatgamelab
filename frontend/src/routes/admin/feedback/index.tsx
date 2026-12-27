import { createFileRoute } from '@tanstack/react-router';
import { validateListSearch, type ListSearch } from '@/common/lib/listQuery';
import { FeedbackManagement } from '@/features/admin/components/FeedbackManagement';
import { FEEDBACK_TABS, type FeedbackTab } from '@/features/admin/hooks/useFeedbackTabs';

export const Route = createFileRoute('/admin/feedback/')({
  // The responses keep their list's query in the URL.
  validateSearch: (search: Record<string, unknown>): ListSearch & { tab?: FeedbackTab } => ({
    ...validateListSearch(search),
    tab: FEEDBACK_TABS.find((t) => t === search.tab),
  }),
  component: FeedbackManagement,
});
