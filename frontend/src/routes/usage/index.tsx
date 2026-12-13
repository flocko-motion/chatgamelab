import { createFileRoute, useSearch } from '@tanstack/react-router';
import { UsagePage, validateUsageSearch } from '@/features/usage';

export const Route = createFileRoute('/usage/')({
  component: Usage,
  // The scope the page is opened for, and the month it shows.
  validateSearch: validateUsageSearch,
});

function Usage() {
  return <UsagePage search={useSearch({ from: '/usage/' })} />;
}
