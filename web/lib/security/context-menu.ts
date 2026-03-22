/**
 * Client-side context menu and DevTools shortcut control.
 *
 * NOTE: This is a deterrent, not a real security measure.
 * A determined user can always bypass client-side restrictions.
 * This exists to discourage casual inspection in production demos.
 */

/**
 * Disable right-click context menu and common DevTools keyboard shortcuts
 * in production mode. Returns a cleanup function to restore defaults.
 *
 * In development mode, returns a no-op cleanup function.
 */
export function disableContextMenu(): () => void {
  if (process.env.NODE_ENV !== "production") {
    return () => {}
  }

  const handleContextMenu = (e: MouseEvent) => {
    e.preventDefault()
  }

  const handleKeyDown = (e: KeyboardEvent) => {
    // F12
    if (e.key === "F12") {
      e.preventDefault()
      return
    }

    // Ctrl+Shift+I (DevTools), Ctrl+Shift+J (Console), Ctrl+U (View Source)
    if (
      e.ctrlKey &&
      e.shiftKey &&
      (e.key === "I" || e.key === "i" || e.key === "J" || e.key === "j")
    ) {
      e.preventDefault()
      return
    }

    if (e.ctrlKey && (e.key === "U" || e.key === "u")) {
      e.preventDefault()
      return
    }

    // Cmd+Option+I (Mac DevTools), Cmd+Option+J (Mac Console)
    if (
      e.metaKey &&
      e.altKey &&
      (e.key === "I" || e.key === "i" || e.key === "J" || e.key === "j")
    ) {
      e.preventDefault()
      return
    }

    // Cmd+U (Mac View Source)
    if (e.metaKey && (e.key === "U" || e.key === "u")) {
      e.preventDefault()
      return
    }
  }

  document.addEventListener("contextmenu", handleContextMenu)
  document.addEventListener("keydown", handleKeyDown)

  return () => {
    document.removeEventListener("contextmenu", handleContextMenu)
    document.removeEventListener("keydown", handleKeyDown)
  }
}
