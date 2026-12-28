import { createFileRoute } from "@tanstack/react-router";
import { HeadsManagement } from "@/features/admin/components/HeadsManagement";

export const Route = createFileRoute("/admin/heads/")({
  component: HeadsManagement,
});
