// @vitest-environment node
import { IncomingMessage, ServerResponse } from 'node:http'
import { Socket } from 'node:net'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { NodeNextRequest, NodeNextResponse } from 'next/dist/server/base-http/node'
import { logRequests } from 'next/dist/server/dev/log-requests'
import config from '../../next.config'

afterEach(() => vi.restoreAllMocks())

describe('Next.js development request log privacy', () => {
  it.each([
    '/reset-password?token=private-canary',
    '/api/auth/reset-password/private-canary',
    '/collection?q=private-canary',
  ])('does not print a private request URL: %s', (url) => {
    const output = vi.spyOn(process.stdout, 'write').mockImplementation(() => true)
    const request = new IncomingMessage(new Socket())
    request.url = url
    request.method = 'GET'
    logRequests({
      request: new NodeNextRequest(request),
      response: new NodeNextResponse(new ServerResponse(request)),
      loggingConfig: config.logging || undefined,
      requestDurationInMs: 1,
    })
    expect(output).not.toHaveBeenCalled()
  })
})
