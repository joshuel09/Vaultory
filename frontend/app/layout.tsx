import type { Metadata, Viewport } from 'next'
import { headers } from 'next/headers'
import './globals.css'

export const metadata: Metadata = {
  title: 'Vaultory',
  description: 'Your collection, kept properly.',
}

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  // Both appearances declared, so the browser chrome matches whichever the collector's system
  // prefers (FR-046).
  themeColor: [
    { media: '(prefers-color-scheme: dark)', color: 'rgb(12 12 16)' },
    { media: '(prefers-color-scheme: light)', color: 'rgb(248 247 245)' },
  ],
}

/**
 * Rendered per request, never ahead of time. Every page's scripts carry that response's nonce
 * (feature 015), and a page prerendered at build time would carry none — the browser would then
 * refuse its scripts. Reading the request headers is what tells the framework so.
 */
export default async function RootLayout({ children }: { children: React.ReactNode }) {
  await headers()
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
