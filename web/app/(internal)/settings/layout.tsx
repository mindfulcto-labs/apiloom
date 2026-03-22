/**
 * Settings layout wrapper.
 *
 * Pass-through to parent (internal) layout. Exists as an
 * extension point for settings-specific providers if needed.
 */
export default function SettingsLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return <>{children}</>
}
