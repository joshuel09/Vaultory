import type { NextConfig } from 'next'
import { API_CONTENT_SECURITY_POLICY, staticSecurityHeaders } from './lib/security-headers'

/** Browser API calls use the same-origin app/api/[...path] transport; Go owns authorization. */
const nextConfig: NextConfig = {
  reactStrictMode: true,
  // Development request URLs can contain recovery tokens or private search text.
  logging: { incomingRequests: false },
  /**
   * Emits .next/standalone: a minimal server.js beside only the node_modules it actually reached.
   * It is what lets the production image ship without the dependency tree or the build toolchain
   * (FR-017), and it is inert for `next dev`, so this costs the development path nothing.
   */
  output: 'standalone',
  /**
   * Two things the trace pulls into standalone that the running server never loads (SC-006):
   *
   * - sharp and libvips — Next's image optimizer, which `images.unoptimized` below switches off.
   *   On Linux the trace carries both the glibc and musl builds of libvips.
   * - typescript — reached through next.config.ts, but standalone's server.js embeds the compiled
   *   config and never reads this file.
   *
   * Verified by booting standalone without them and serving pages. Turning the optimizer back on
   * means removing the sharp entries here, or images will fail at runtime rather than at build.
   */
  outputFileTracingExcludes: {
    '*': ['node_modules/sharp/**', 'node_modules/@img/**', 'node_modules/typescript/**'],
  },
  /**
   * The headers every response carries, page or not: framing, type sniffing, referrer, and HSTS in a
   * production build (feature 015). Middleware sets the fresh nonce policy for pages; API routes
   * receive a fixed data-only policy here, including auth and locally generated gateway errors.
   */
  async headers() {
    return [
      {
        source: '/:path*',
        headers: staticSecurityHeaders({ production: process.env.NODE_ENV === 'production' }),
      },
      { source: '/api/:path*', headers: [{ key: 'Content-Security-Policy', value: API_CONTENT_SECURITY_POLICY }] },
    ]
  },
  experimental: {
    // Keep middleware body cloning above Go's 10 MiB image + 1 MiB envelope limit.
    middlewareClientMaxBodySize: '12mb',
  },
  images: {
    // Renditions are already 800x1000 and served from an authorized path; the optimizer would
    // strip the session and re-fetch server-side. See research.md Decision 2.
    unoptimized: true,
  },
}

export default nextConfig
