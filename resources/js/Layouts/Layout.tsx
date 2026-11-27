import { useState, type ReactNode } from 'react'
import { Link, usePage } from '@inertiajs/react'

import { routes } from '@/routes'
import type { AuthPageProps } from '@/types/payloads'

type LayoutProps = {
  admin?: boolean
  children: ReactNode
}

type FlashType = 'success' | 'error' | 'warning' | 'info'

export type FlashMessage = {
  id: string
  type: FlashType
  message: string
}

const navLinkClass = 'px-2 py-1 text-[#8f8a7d] transition hover:text-[#f2ead8]'

const flashClass: Record<FlashType, string> = {
  success: 'border-[#8df7a4] text-[#8df7a4]',
  error: 'border-destructive text-[#ff875f]',
  warning: 'border-primary text-primary',
  info: 'border-[#2f3a37] text-[#e4dfd2]',
}

export function FlashMessages({ flashes }: { flashes: FlashMessage[] }) {
  const [dismissed, setDismissed] = useState<string[]>([])
  const visible = flashes.filter((flash) => !dismissed.includes(flash.id))

  if (visible.length === 0) {
    return null
  }

  return (
    <div className="fixed bottom-4 right-4 z-50 w-full max-w-sm space-y-2" role="status" aria-live="polite">
      {visible.map((flash) => (
        <div
          key={flash.id}
          className={`flex items-start justify-between gap-3 border bg-[#101414] px-4 py-3 text-sm shadow-lg shadow-black/40 ${flashClass[flash.type]}`}
        >
          <span>{flash.message}</span>
          <button
            type="button"
            className="text-[#8f8a7d] transition hover:text-[#f2ead8]"
            onClick={() => setDismissed([...dismissed, flash.id])}
            aria-label="Dismiss"
          >
            &times;
          </button>
        </div>
      ))}
    </div>
  )
}

export default function Layout({ admin = false, children }: LayoutProps) {
  const page = usePage<Partial<AuthPageProps>>()
  const isAuthenticated = page.props.auth?.isAuthenticated ?? false
  const flashes = Array.isArray(page.flash) ? (page.flash as FlashMessage[]) : []

  return (
    <div className="relative flex min-h-screen flex-col overflow-hidden bg-[#090b0d] text-[#e4dfd2]">
      <div
        className="pointer-events-none absolute inset-0 opacity-60"
        style={{
          backgroundImage:
            'radial-gradient(circle at 12% 18%, #f2ead8 0 1px, transparent 1.5px), radial-gradient(circle at 82% 22%, #aaa393 0 1px, transparent 1.5px), radial-gradient(circle at 67% 72%, #f2ead8 0 1px, transparent 1.5px), radial-gradient(circle at 24% 83%, #8f8a7d 0 1px, transparent 1.5px)',
        }}
      />
      <header className="relative">
        <div className="mx-auto flex w-full max-w-[960px] items-center justify-between px-4 py-3">
          {admin ? (
            <a className="text-sm font-semibold text-[#f2ead8]" href={routes.homePage()}>Morten Vistisen</a>
          ) : (
            <Link className="inline-flex items-center gap-3 text-sm font-semibold text-[#f2ead8]" href={routes.homePage.path()}>
              <span className="grid size-8 grid-cols-2 gap-1 border border-[#2f3a37] bg-[#101414] p-1 shadow-sm shadow-black/40">
                <span className="border border-[#8df7a4]" />
                <span className="border border-[#2f3a37]" />
                <span className="border border-[#2f3a37]" />
                <span className="bg-[#8df7a4]" />
              </span>
              <span>Andurel.</span>
            </Link>
          )}
          {!admin && (
            <nav className="flex flex-wrap items-center justify-end gap-3 text-sm">
              <a className={navLinkClass} href="https://andurel.com">Documentation</a>
              {isAuthenticated ? (
                <Link className={navLinkClass} href={routes.sessionDestroy.path()} method="delete" as="button">
                  Sign out
                </Link>
              ) : (
                <>
                  <Link className={navLinkClass} href={routes.sessionNew.path()}>Log in</Link>
                  <Link className={navLinkClass} href={routes.registrationNew.path()}>Register</Link>
                </>
              )}
            </nav>
          )}
        </div>
      </header>
      <main className="relative flex flex-1 items-center justify-center px-6 py-6">{children}</main>
      <footer className="relative py-3 text-center text-sm text-[#8f8a7d]">&copy; {new Date().getFullYear()} {admin ? 'Morten Vistisen' : 'andurel.'}</footer>
      <FlashMessages flashes={flashes} />
    </div>
  )
}
