import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { useEffect, useRef } from 'react';
import { useAuth0 } from '@auth0/auth0-react';
import { Center, Loader, Button, Stack } from '@mantine/core';
import { HelperText, StatusText } from '@components/typography';
import { ROUTES } from '@/common/routes/routes';
import { authLogger } from '@/config/logger';
import { peekReturnTo } from '@/common/lib/returnTo';

export const Route = createFileRoute('/auth/login/auth0/callback')({
  component: Auth0Callback,
});

function Auth0Callback() {
  const { isLoading, error, isAuthenticated } = useAuth0();
  const navigate = useNavigate();
  const hasNavigated = useRef(false);

  useEffect(() => {
    if (isLoading || hasNavigated.current) return;

    // Check for error params in URL (Auth0 may redirect back with error)
    const urlParams = new URLSearchParams(window.location.search);
    const urlError = urlParams.get('error');
    const urlErrorDesc = urlParams.get('error_description');

    if (urlError) {
      authLogger.error('Auth0 callback URL error', { error: urlError, description: urlErrorDesc });
      // Don't redirect to login — that causes an infinite loop in production.
      // The error UI below will render instead.
      return;
    }

    if (isAuthenticated) {
      hasNavigated.current = true;
      // Peek only: a new user still has to register, and the form takes it afterwards.
      const returnTo = peekReturnTo();
      authLogger.debug('Auth0 callback: authenticated, redirecting', { returnTo });
      navigate({ to: (returnTo ?? ROUTES.DASHBOARD) as '/' });
    }
    // If not authenticated and not loading, Auth0Provider is still processing
    // the callback (exchanging code for tokens). Wait for the next render.
  }, [isLoading, isAuthenticated, navigate]);

  if (isLoading) {
    return (
      <Center h="100vh">
        <div style={{ textAlign: 'center' }}>
          <Loader size="lg" mb="md" />
          <StatusText>Completing authentication...</StatusText>
        </div>
      </Center>
    );
  }

  // Show error from Auth0 SDK or from URL params
  const urlParams = new URLSearchParams(window.location.search);
  const urlError = urlParams.get('error_description') || urlParams.get('error');
  const displayError = error?.message || urlError;

  if (displayError) {
    return (
      <Center h="100vh">
        <Stack align="center" gap="md">
          <StatusText c="red">
            Authentication failed
          </StatusText>
          <HelperText c="dimmed" maw={400} ta="center">
            {displayError}
          </HelperText>
          <Button
            variant="outline"
            onClick={() => navigate({ to: ROUTES.AUTH_LOGIN })}
          >
            Try again
          </Button>
        </Stack>
      </Center>
    );
  }

  return (
    <Center h="100vh">
      <Loader size="lg" />
    </Center>
  );
}
