import { createFileRoute } from '@tanstack/react-router';
import { validateListSearch } from '@/common/lib/listQuery';
import { FeedbackPage } from '@/features/feedback';

export const Route = createFileRoute('/admin/feedback/')({
  validateSearch: validateListSearch,
  component: FeedbackPage,
});
