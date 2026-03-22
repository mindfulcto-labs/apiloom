export type TourStep = {
  target: string
  title: string
  content: string
  placement: "top" | "bottom" | "left" | "right"
}

export const TOUR_STEPS: TourStep[] = [
  {
    target: "[data-tour='sidebar']",
    title: "Navigate Your API Platform",
    content:
      "The sidebar contains every tool you need -- from route management to analytics. Sections are grouped by function so you can find things fast.",
    placement: "right",
  },
  {
    target: "[data-tour='nav-dashboard']",
    title: "Start with the Dashboard",
    content:
      "Your real-time overview of API health, traffic volume, and error rates. This is the first place to look when something feels off.",
    placement: "right",
  },
  {
    target: "[data-tour='nav-routes']",
    title: "Manage API Routes",
    content:
      "Create and configure your API endpoints here. Each route maps an incoming path to one or more backend services.",
    placement: "right",
  },
  {
    target: "[data-tour='nav-intelligence']",
    title: "API Intelligence",
    content:
      "Visualize how your services, routes, and consumers connect. The dependency graph updates automatically as your platform grows.",
    placement: "right",
  },
  {
    target: "[data-tour='nav-ai-gateway']",
    title: "AI Gateway",
    content:
      "Proxy and govern LLM requests through Apiloom. Track token usage, enforce budgets, and route across multiple providers.",
    placement: "right",
  },
  {
    target: "[data-tour='help-button']",
    title: "Need Help?",
    content:
      "Click the ? button anytime for context-sensitive help about the page you are on. Each page has specific tips and a link to documentation.",
    placement: "top",
  },
]
