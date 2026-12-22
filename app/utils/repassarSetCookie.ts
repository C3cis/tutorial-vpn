import { appendResponseHeader } from 'h3'
import type { H3Event } from 'h3'

export function repassarSetCookie(event: H3Event | undefined, response: Response): void {
  if (!import.meta.server || !event || event.node.res.headersSent) return

  for (const cookie of response.headers.getSetCookie()) {
    appendResponseHeader(event, 'set-cookie', cookie)
  }
}
