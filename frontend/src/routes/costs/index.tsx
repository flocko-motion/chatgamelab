import { createFileRoute, useSearch } from '@tanstack/react-router';
import { CostsPage, validateCostsSearch } from '@/features/costs';

export const Route = createFileRoute('/costs/')({
  component: Costs,
  // The scope the page is opened for, and the month it shows.
  validateSearch: validateCostsSearch,
});

function Costs() {
  return <CostsPage search={useSearch({ from: '/costs/' })} />;
}
