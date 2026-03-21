"use client"

import { PortalLayout } from "@/components/portal/portal-layout"

export default function InternalLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return <PortalLayout>{children}</PortalLayout>
}
