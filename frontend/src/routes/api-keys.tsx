import { createFileRoute } from '@tanstack/react-router';
import { ApiKeyManagement } from '@/features/api-keys/components/ApiKeyManagement';
import { validateListSearch } from '@/common/lib/listQuery';

export const Route = createFileRoute("/api-keys")({
  validateSearch: validateListSearch,
  component: ApiKeysPage,
});

function ApiKeysPage() {
  return <ApiKeyManagement />;
}
