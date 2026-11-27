import { routes } from '../../routes'
import { Breadcrumbs, Byline, Content, Cover, date, Metadata, Page, Related } from './components'
import type { PublicNewsletterProps } from '../../types/payloads'
export default function Newsletter({ item, content, headings: pageHeadings, related: pageRelated }: PublicNewsletterProps) {
  const headings = pageHeadings ?? [], related = pageRelated ?? []
  return <Page title={item.metaTitle || item.title} description={item.metaDescription}><div className="public-shell py-8 sm:py-12"><Breadcrumbs items={[[ 'Home', routes.homePage.path() ], ['Newsletters', routes.newsletterIndex.path()], [item.title]]} /><header className="my-8 sm:my-10"><h1 className="public-show-title text-[#f2ead8]">{item.title}</h1><Byline /></header><Metadata items={[[ 'Released', date(item.releasedAt) ], ['Type', 'Newsletter'], ['Status', 'Published']]} /><Cover src={item.imageLink} title={item.title} /><Content content={content} headings={headings} /><Related title="Related newsletters" items={related} href={newsletter => routes.newsletterShow.path(newsletter.slug)} label={newsletter => date(newsletter.releasedAt)} /></div></Page>
}
