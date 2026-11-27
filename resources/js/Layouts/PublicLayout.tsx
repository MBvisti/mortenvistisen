import { Link, usePage } from '@inertiajs/react'
import { Mail } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { routes } from '../routes'
import { FlashMessages, type FlashMessage } from './Layout'

export function SocialLinks({ className }: { className: string }) {
  return <ul className={className}>{[
    { label: 'X', href: 'https://x.com/mbvlabs', icon: <svg viewBox="0 0 24 24" aria-hidden="true" className="h-4 w-4 fill-current"><path d="M13.3174 10.7749L19.1457 4H17.7646L12.7039 9.88256L8.66193 4H4L10.1122 12.8955L4 20H5.38119L10.7254 13.7878L14.994 20H19.656L13.3171 10.7749H13.3174ZM11.4257 12.9738L10.8064 12.0881L5.87886 5.03974H8.00029L11.9769 10.728L12.5962 11.6137L17.7652 19.0075H15.6438L11.4257 12.9742V12.9738Z" /></svg> },
    { label: 'GitHub', href: 'https://github.com/mbvisti', icon: <svg viewBox="0 0 24 24" aria-hidden="true" className="h-4 w-4 fill-current"><path fillRule="evenodd" d="M12 2C6.475 2 2 6.588 2 12.253c0 4.537 2.862 8.369 6.838 9.727.5.09.687-.218.687-.487 0-.243-.013-1.05-.013-1.91C7 20.059 6.35 18.957 6.15 18.38c-.113-.295-.6-1.205-1.025-1.448-.35-.192-.85-.667-.013-.68.788-.012 1.35.744 1.538 1.051.9 1.551 2.338 1.116 2.912.846.088-.666.35-1.115.638-1.371-2.225-.256-4.55-1.14-4.55-5.062 0-1.115.387-2.038 1.025-2.756-.1-.256-.45-1.307.1-2.717 0 0 .837-.269 2.75 1.051.8-.23 1.65-.346 2.5-.346.85 0 1.7.115 2.5.346 1.912-1.333 2.75-1.05 2.75-1.05.55 1.409.2 2.46.1 2.716.637.718 1.025 1.628 1.025 2.756 0 3.934-2.337 4.806-4.562 5.062.362.32.675.936.675 1.897 0 1.371-.013 2.473-.013 2.82 0 .268.188.589.688.486a10.039 10.039 0 0 0 4.932-3.74A10.447 10.447 0 0 0 22 12.253C22 6.588 17.525 2 12 2Z" /></svg> },
    { label: 'LinkedIn', href: 'https://linkedin.com/in/mortenvistisen', icon: <svg viewBox="0 0 24 24" aria-hidden="true" className="h-4 w-4 fill-current"><path d="M18.335 18.339H15.67v-4.177c0-.996-.02-2.278-1.39-2.278-1.389 0-1.601 1.084-1.601 2.205v4.25h-2.666V9.75h2.56v1.17h.035c.358-.674 1.228-1.387 2.528-1.387 2.7 0 3.2 1.778 3.2 4.091v4.715zM7.003 8.575a1.546 1.546 0 01-1.548-1.549 1.548 1.548 0 111.547 1.549zm1.336 9.764H5.666V9.75H8.34v8.589zM19.67 3H4.329C3.593 3 3 3.58 3 4.297v15.406C3 20.42 3.594 21 4.328 21h15.338C20.4 21 21 20.42 21 19.703V4.297C21 3.58 20.4 3 19.666 3h.003z" /></svg> },
    { label: 'YouTube', href: 'https://www.youtube.com/@mbvlabs', icon: <svg viewBox="0 0 24 24" aria-hidden="true" className="h-4 w-4 fill-current"><path d="M23.498 6.186a2.987 2.987 0 0 0-2.104-2.115C19.505 3.546 12 3.546 12 3.546s-7.505 0-9.394.525A2.987 2.987 0 0 0 .502 6.186C0 8.07 0 12 0 12s0 3.93.502 5.814a2.987 2.987 0 0 0 2.104 2.115c1.889.525 9.394.525 9.394.525s7.505 0 9.394-.525a2.987 2.987 0 0 0 2.104-2.115C24 15.93 24 12 24 12s0-3.93-.502-5.814ZM9.546 15.569V8.431L15.818 12l-6.272 3.569Z" /></svg> },
    { label: 'Twitch', href: 'https://twitch.tv/mbvlabs', icon: <svg viewBox="0 0 24 24" aria-hidden="true" className="h-4 w-4 fill-current"><path d="M11.571 4.714h1.715v5.143H11.57zm4.715 0H18v5.143h-1.714zM6 0L1.714 4.286v15.428h5.143V24l4.286-4.286h3.428L22.286 12V0zm14.571 11.143l-3.428 3.428h-3.429l-3 3v-3H6.857V1.714h13.714Z" /></svg> },
    { label: 'blog@mortenvistisen.com', href: 'mailto:blog@mortenvistisen.com', icon: <Mail size={16} aria-hidden="true" /> },
  ].map(({ label, href, icon }) => <li key={href}><a className="public-text-link inline-flex items-center gap-2" href={href} {...(href.startsWith('https:') ? { target: '_blank', rel: 'noopener' } : {})}>{icon}<span>{label}</span></a></li>)}</ul>
}

export default function PublicLayout({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false)
  const page = usePage()
  const flashes = Array.isArray(page.flash) ? page.flash as FlashMessage[] : []
  const links = [
    ['Writing', routes.postIndex.path()], ['Newsletters', routes.newsletterIndex.path()],
    ['Projects', routes.projectIndex.path()], ['About', routes.aboutPage.path()],
  ]
  return <div id="top" className="public-site min-h-screen flex flex-col">
    <a className="public-skip-link" href="#main-content">Skip to content</a>
    <header>
      <div className="public-shell flex min-h-16 items-center gap-5">
        <Link className="shrink-0 text-sm font-bold uppercase tracking-tight text-[#f2ead8]" href={routes.homePage.path()} aria-label="Morten Vistisen home"><span className="hidden sm:inline">Morten Vistisen</span><span className="sm:hidden">MV</span></Link>
        <nav className="ml-auto hidden min-w-0 overflow-x-auto md:block" aria-label="Primary navigation"><ul className="flex w-max items-center gap-1 text-[0.68rem] font-medium uppercase tracking-[0.12em] text-[#aaa393]">{links.map(([label, href]) => <li key={href}><Link className="public-nav-link" href={href}>{label}</Link></li>)}</ul></nav>
        <button className="ml-auto inline-flex h-11 w-11 items-center justify-center text-[#f2ead8] md:hidden" type="button" aria-label="Open menu" aria-controls="mobile-navigation" aria-expanded={open} onClick={() => setOpen(true)}><svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M4 7H20M4 17H20" stroke="currentColor" strokeWidth="2" strokeLinecap="round" /></svg></button>
      </div>
      {open && <div id="mobile-navigation" className="fixed inset-0 z-50 min-h-screen overflow-y-auto bg-[#ff6b1a] px-5 py-4 text-[#130f0b] md:hidden">
        <div className="flex items-center justify-between"><Link className="text-sm font-bold uppercase tracking-tight" href={routes.homePage.path()} onClick={() => setOpen(false)}>Morten Vistisen</Link><button className="inline-flex h-11 w-11 items-center justify-center" type="button" aria-label="Close menu" onClick={() => setOpen(false)}><svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" aria-hidden="true"><path d="M5 5L19 19M19 5L5 19" stroke="currentColor" strokeWidth="2" strokeLinecap="round" /></svg></button></div>
        <nav className="mt-12" aria-label="Mobile navigation"><ul>{[['Home', routes.homePage.path()], ...links].map(([label, href], i) => <li key={href}><Link className={`block border-t py-5 font-heading text-4xl font-bold uppercase ${i === links.length ? 'border-b' : ''}`} href={href} onClick={() => setOpen(false)}>{label}</Link></li>)}</ul></nav>
      </div>}
    </header>
    {children}
    <footer className="mt-3 border-t border-[#2f3a37] bg-[#101414]"><div className="public-shell grid grid-cols-1 gap-10 py-10 md:grid-cols-12 md:py-14">
      <div className="md:col-span-6"><p className="public-label text-[#8df7a4]">Morten Vistisen / 2026</p><h2 className="public-card-heading mt-6 max-w-xl">Practical software. Clear thinking.</h2><p className="mt-5 max-w-lg leading-7 text-[#aaa393]">Notes on building with Go, distributed systems, and product-minded engineering.</p></div>
      <nav className="md:col-span-3" aria-label="Footer navigation"><h3 className="public-label text-[#8f8a7d]">Index</h3><ul className="mt-5 space-y-3 text-sm text-[#aaa393]">{links.map(([label, href]) => <li key={href}><Link className="public-text-link" href={href}>{label}</Link></li>)}</ul></nav>
      <nav className="md:col-span-3" aria-label="Social links"><h3 className="public-label text-[#8f8a7d]">Elsewhere</h3><SocialLinks className="mt-5 space-y-3 text-sm text-[#aaa393]" /></nav>
      <div className="flex flex-col gap-3 border-t border-[#2f3a37] pt-6 text-xs text-[#8f8a7d] md:col-span-12 md:flex-row md:items-center md:justify-between"><p>© {new Date().getFullYear()} Morten Vistisen. All rights reserved.</p><a className="public-text-link uppercase tracking-[0.12em]" href="https://andurel.com" target="_blank" rel="noopener">Built with Andurel</a></div>
    </div></footer>
    <FlashMessages flashes={flashes} />
  </div>
}
