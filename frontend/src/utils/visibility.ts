/**
 * Observes whether an element is actively visible in the viewport (false when off-screen or inside a `display: none` ancestor).
 * Returns a cleanup function that disconnects the observer.
 */
export function observeElementVisibility(
  node: Element,
  onChange: (visible: boolean) => void
): () => void {
  if (typeof IntersectionObserver === 'undefined') {
    onChange(true)
    return () => {}
  }

  const observer = new IntersectionObserver((entries) => {
    const visible = entries[0]?.isIntersecting ?? true
    onChange(visible)
  })
  observer.observe(node)

  return () => observer.disconnect()
}
