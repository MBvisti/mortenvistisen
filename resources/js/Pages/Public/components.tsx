import { Link } from '@inertiajs/react'
import { useEffect, useState, type ReactNode } from 'react'
import PublicLayout from '../../Layouts/PublicLayout'
import { routes } from '../../routes'
import type { PublicHeading, PublicNewsletter, PublicPost, PublicProject } from '../../types/payloads'
import Seo from './Seo'

export const date = (value: string | null) => value ? value.slice(0, 10).split('-').reverse().join('.') : 'DATE PENDING'
export const panelLink = 'public-panel public-panel-link public-text-link flex min-h-72 flex-col justify-between'
export function Page({ title, description, children }: { title: string; description?: string; children: ReactNode }) {
  return <PublicLayout><Seo title={title} description={description} /><main id="main-content" className="flex-1">{children}</main></PublicLayout>
}
export function Breadcrumbs({ items }: { items: [string, string?][] }) {
  return <nav className="public-breadcrumb" aria-label="Breadcrumb"><ol className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">{items.map(([label, url], i) => <li className="min-w-0" key={label}>{i > 0 && <span aria-hidden="true" className="mr-2">/</span>}{url ? <Link className="public-text-link break-words text-[#8df7a4]" href={url}>{label}</Link> : <span className="break-words text-[#e4dfd2]" aria-current="page">{label}</span>}</li>)}</ol></nav>
}
export function Pagination({ path, page, total }: { path: string; page: number; total: number }) {
  const url = (n: number) => n <= 1 ? path : `${path}?page=${n}`
  return total > 1 ? <nav className="mt-10 flex flex-wrap items-center justify-between gap-4 border-t border-[#2f3a37] pt-6" aria-label="Pagination">{page > 1 ? <Link className="public-text-link public-label text-[#8df7a4]" href={url(page - 1)}>← Previous</Link> : <span />}<span className="public-label text-[#8f8a7d]">Page {page} / {total}</span>{page < total ? <Link className="public-text-link public-label text-[#8df7a4]" href={url(page + 1)}>Next →</Link> : <span />}</nav> : null
}
export function Empty({ children }: { children: ReactNode }) { return <div className="public-panel"><p className="public-label text-[#8df7a4]">Signal pending</p><p className="mt-4 text-[#aaa393]">{children}</p></div> }
export function PostCard({ item, className = panelLink, landing = false }: { item: PublicPost; className?: string; landing?: boolean }) {
  return <Link className={className} href={routes.postShow.path(item.slug)}><div><div className="mb-8 flex flex-wrap items-center justify-between gap-3"><p className="public-label text-[#8df7a4]">{landing && 'Article / '}{date(item.firstPublishedAt)}</p>{item.readTime != null && <p className="public-label text-[#8f8a7d]">{item.readTime} min read</p>}</div>{landing ? <h3 className="public-card-heading">{item.title}</h3> : <h2 className="public-card-heading">{item.title}</h2>}</div>{item.excerpt && <p className={`mt-8 leading-7 text-[#aaa393] ${landing ? 'max-w-2xl text-base' : ''}`}>{item.excerpt}</p>}</Link>
}
export function ProjectCard({ item, className = panelLink, landing = false }: { item: PublicProject; className?: string; landing?: boolean }) {
  return <Link className={className} href={routes.projectShow.path(item.slug)}><div><div className="mb-8 flex flex-wrap items-center justify-between gap-3"><p className="public-label text-[#8df7a4]">{landing && 'Project / '}{date(item.startedAt)}</p><p className="public-label text-[#8f8a7d]">{item.status}</p></div>{landing ? <h3 className="public-card-heading">{item.title}</h3> : <h2 className="public-card-heading">{item.title}</h2>}</div><p className="mt-8 leading-7 text-[#aaa393]">{item.description}</p></Link>
}
export function NewsletterCard({ item, className = panelLink, landing = false }: { item: PublicNewsletter; className?: string; landing?: boolean }) {
  return <Link className={className} href={routes.newsletterShow.path(item.slug)}><div><p className="public-label mb-8 text-[#8df7a4]">{landing && 'Latest issue / '}{date(item.releasedAt)}</p>{landing ? <h3 className="public-card-heading">{item.title}</h3> : <h2 className="public-card-heading">{item.title}</h2>}</div><p className={`mt-8 leading-7 text-[#aaa393] ${landing ? 'max-w-3xl text-base' : ''}`}>{item.metaDescription}</p></Link>
}
export function Byline() { return <p className="public-label mt-5 text-[#8f8a7d]">By <Link className="public-text-link text-[#8df7a4]" href={routes.aboutPage.path()} rel="author">Morten Vistisen</Link></p> }
export function Metadata({ items }: { items: [string, ReactNode][] }) { return <div className="public-show-meta">{items.map(([label, value], i) => <div className="public-show-meta-item" key={label}><p className="public-label text-[#8df7a4]">{String(i + 1).padStart(2, '0')} / {label}</p><div className="mt-4 text-sm leading-6 text-[#e4dfd2]">{value}</div></div>)}</div> }
export function Content({ content, headings, children }: { content: string; headings: PublicHeading[]; children?: ReactNode }) {
  const [active, setActive] = useState('')
  useEffect(() => {
    if (!headings.length || typeof IntersectionObserver === 'undefined') return
    const observer = new IntersectionObserver(entries => { for (const entry of entries) if (entry.isIntersecting) setActive(entry.target.id) }, { rootMargin: '0px 0px -70% 0px' })
    headings.forEach(h => { const element = document.getElementById(h.id); if (element) observer.observe(element) })
    return () => observer.disconnect()
  }, [headings])
  return <div className={`public-article-content mt-10 sm:mt-12 ${headings.length ? 'public-article-content-with-toc' : ''}`}>
    {headings.length > 0 && <aside className="public-toc" aria-label="Table of contents"><p className="public-label text-[#8df7a4]">On this page</p><ol className="mt-5 space-y-3">{headings.map((h, i) => <li key={h.id}><a className={`public-toc-link ${active === h.id ? 'public-toc-link-active' : ''}`} href={`#${h.id}`}><span aria-hidden="true">{String(i + 1).padStart(2, '0')} /</span> {h.text}</a></li>)}</ol></aside>}
    <div className="min-w-0"><article className="prose prose-public max-w-none min-w-0 prose-headings:font-heading prose-headings:font-bold prose-headings:uppercase prose-pre:border prose-pre:border-[#2f3a37] prose-img:h-auto prose-img:w-full prose-img:border prose-img:border-[#2f3a37] [&_h2]:scroll-mt-8" dangerouslySetInnerHTML={{ __html: content }} />{children}</div>
  </div>
}
export function Cover({ src, title }: { src: string | null; title: string }) { return src?.trim() ? <img className="mt-10 aspect-video w-full border border-[#2f3a37] object-cover sm:mt-12" src={src} alt={`${title} cover image`} width="1600" height="900" decoding="async" /> : null }
export function Related<T extends { slug: string; title: string }>({ title, items, href, label }: { title: string; items: T[]; href: (item: T) => string; label: (item: T) => string }) { return items.length > 0 ? <section className="mt-12 border-t border-[#2f3a37] pt-10"><h2 className="public-heading text-[#f2ead8]">{title}</h2><div className="mt-6 grid grid-cols-1 gap-3 md:grid-cols-3">{items.map(item => <Link key={item.slug} className="public-panel public-panel-link public-text-link" href={href(item)}><p className="public-label text-[#8df7a4]">{label(item)}</p><h3 className="public-card-heading mt-6">{item.title}</h3></Link>)}</div></section> : null }
