import { createFileRoute } from "@tanstack/react-router";
import { EmbeddedFeedback } from "@/features/feedback";

/** The feedback form alone, as an embedded game shows it; the root layout puts nothing around it. */
export const Route = createFileRoute("/sessions/$sessionId_/feedback")({
  validateSearch: (search): { lang?: string } =>
    typeof search.lang === "string" ? { lang: search.lang } : {},
  component: FeedbackPage,
});

function FeedbackPage() {
  const { sessionId } = Route.useParams();
  const { lang } = Route.useSearch();
  return <EmbeddedFeedback sessionId={sessionId} language={lang} />;
}
