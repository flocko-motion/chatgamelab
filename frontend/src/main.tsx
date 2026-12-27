// Loads runtime config (/api/config) before the app renders. Keep it first.
// schemaf's codegen requires this exact first import (runtime config before render).
// eslint-disable-next-line no-restricted-imports
import './api/generated/config.gen';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import '@mantine/core/styles.css';
import '@mantine/dates/styles.css';
import '@mantine/notifications/styles.css';
import './mobile-inputs.css';
import './assets/fonts/fonts.css';
import './global.css';
import { initSentry } from './config/sentry';
import { AppProviders } from './providers/AppProviders';
import { i18nReady } from './i18n';

initSentry();

await i18nReady;

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <AppProviders />
  </StrictMode>,
);
