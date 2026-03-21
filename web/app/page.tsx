import { redirect } from "next/navigation";

// Default entry redirects to the internal portal dashboard.
// The (internal) route group will contain all internal portal pages.
export default function HomePage() {
  redirect("/dashboard");
}
