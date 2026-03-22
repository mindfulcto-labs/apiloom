import { redirect } from "next/navigation"

// Server-side fallback: redirect to /dashboard.
// Middleware handles role-aware routing for authenticated users,
// so this only fires if middleware is bypassed or user is unauthenticated.
export default function HomePage() {
  redirect("/dashboard")
}
