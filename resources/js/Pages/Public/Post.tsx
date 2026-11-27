import { routes } from '../../routes'
import { Link } from '@inertiajs/react'
import { Breadcrumbs, Byline, Content, Cover, date, Metadata, Page, Related } from './components'
import type { PublicPostProps } from '../../types/payloads'
export default function Post({ item, content, headings: pageHeadings, related: pageRelated, tags: pageTags, archivePage }: PublicPostProps) {
  const headings = pageHeadings ?? [], related = pageRelated ?? [], tags = pageTags ?? []
  const tagList = (list: typeof tags) => <ul className="flex flex-wrap gap-2">{list.map(tag => <li key={tag.title} className="max-w-full break-words border border-[#52605c] px-2 py-1 text-xs leading-5 text-[#e4dfd2]">{tag.title}</li>)}</ul>
  return <Page title={item.metaTitle || item.title} description={item.metaDescription || item.excerpt || undefined}><div className="public-shell py-8 sm:py-12"><Breadcrumbs items={[[ 'Home', routes.homePage.path() ], ['Posts', routes.postIndex.path()], [item.title]]} /><header className="my-8 sm:my-10"><h1 className="public-show-title text-[#f2ead8]">{item.title}</h1><Byline /></header><Metadata items={[
    ['Published', <>{date(item.firstPublishedAt)}{item.firstPublishedAt && item.updatedAt && item.updatedAt > item.firstPublishedAt && <><span className="mx-2 align-middle text-[0.4rem] text-[#8f8a7d]" aria-hidden="true">●</span><span className="text-[#8f8a7d]">Updated {date(item.updatedAt)}</span></>}</>],
    ['Read time', item.readTime != null ? `${item.readTime} min read` : 'Not listed'],
    ['Tags', tags.length ? <>{tagList(tags.slice(0, 3))}{tags.length > 3 && <details className="group mt-3"><summary className="public-label cursor-pointer text-[#8df7a4]"><span className="group-open:hidden">Show {tags.length - 3} more</span><span className="hidden group-open:inline">Show less</span></summary><div className="mt-3">{tagList(tags.slice(3))}</div></details>}</> : <span className="text-[#8f8a7d]">No tags</span>],
  ]} /><Cover src={item.imageLink} title={item.title} /><Content content={content} headings={headings} />{archivePage > 1 && <p className="mt-8"><Link className="public-text-link text-[#8df7a4]" href={`${routes.postIndex.path()}?page=${archivePage}`}>Browse more posts from this part of the archive →</Link></p>}<Related title="Related writing" items={related} href={post => routes.postShow.path(post.slug)} label={post => date(post.firstPublishedAt)} /></div></Page>
}
