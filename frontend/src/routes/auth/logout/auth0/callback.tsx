import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { useEffect } from 'react';
import { Center, Loader } from '@mantine/core';
import { StatusText } from '@components/typography';
import { ROUTES } from '@/common/routes/routes';
import { authLogger } from '@/config/logger';

export const Route = createFileRoute('/auth/logout/auth0/callback')({
  component: Auth0LogoutCallback,
});

function Auth0LogoutCallback() {
  const navigate = useNavigate();

  useEffect(() => {
    const handleLogoutCallback = () => {
      try {
        authLogger.debug('Processing logout callback completion');
        // Navigate to routing hub — it decides where the user should go
        navigate({ to: ROUTES.HOME });
      } catch (err) {
        authLogger.error('Auth0 logout callback error', { error: err });
        navigate({ to: ROUTES.HOME });
      }
    };

    // Small delay to ensure the page loads properly
    const timer = setTimeout(handleLogoutCallback, 100);

    return () => clearTimeout(timer);
  }, [navigate]);

  return (
    <Center h="100vh">
      <div style={{ textAlign: 'center' }}>
        <Loader size="lg" mb="md" />
        <StatusText>Completing logout...</StatusText>
      </div>
    </Center>
  );
}
