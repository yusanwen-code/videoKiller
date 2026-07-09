import type { AppApi, WailsEventHandlers } from './types/api'

export {}

declare global {
  interface Window {
    go?: {
      app?: {
        App?: AppApi
      }
    }
    runtime?: {
      EventsOn: <T>(eventName: string, callback: (data: T) => void) => () => void
      EventsOff: (eventName: string) => void
    } & WailsEventHandlers
  }
}
