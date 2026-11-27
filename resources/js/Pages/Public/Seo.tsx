import { Head, usePage } from '@inertiajs/react'
import { routes } from '../../routes'
import type { PublicNewsletter, PublicPost, PublicProject, PublicPostProps, PublicPostsProps } from '../../types/payloads'

const portrait = 'https://media.mortenvistisen.com/mig_selv-removebg-preview.png'
const descriptions = {
  Posts: 'Read practical articles by Morten Vistisen about Go, software engineering, maintainable systems, product development, and building useful online businesses.',
  Projects: 'Explore software products, open-source tools, and practical experiments built by Morten Vistisen, a Danish software engineer and independent maker.',
  Newsletters: "Read Morten Vistisen's field notes and newsletters about software engineering, building useful products, independent work, and lessons from the workshop.",
}
type Node = Record<string, unknown>
type Item = PublicPost | PublicProject | PublicNewsletter
type Props = Partial<Pick<PublicPostProps, 'tags'> & Pick<PublicPostsProps, 'currentPage' | 'totalPages'>> & {
  item?: Item
  items?: Item[]
}
const ref = (id: string) => ({ '@id': id })
const pageURL = (url: string, page: number) => page > 1 ? `${url}?page=${page}` : url

export default function Seo({ title, description = '' }: { title: string; description?: string }) {
  const page = usePage()
  const name = page.component.replace('Public/', '')
  const props = page.props as unknown as Props
  const site = routes.homePage()
  const home = routes.homePage()
  const about = routes.aboutPage()
  const collections = {
    Posts: { url: routes.postIndex(), name: 'Writing', description: 'Articles on Go, practical systems, products, and engineering.', label: 'Posts', link: (slug: string) => routes.postShow(slug) },
    Projects: { url: routes.projectIndex(), name: 'Projects', description: 'Products and experiments built by Morten Vistisen.', label: 'Projects', link: (slug: string) => routes.projectShow(slug) },
    Newsletters: { url: routes.newsletterIndex(), name: 'Newsletters', description: 'Field notes and dispatches on software, products, and independent work.', label: 'Newsletters', link: (slug: string) => routes.newsletterShow(slug) },
  }
  const collectionName = name === 'Post' ? 'Posts' : name === 'Project' ? 'Projects' : name === 'Newsletter' ? 'Newsletters' : name
  const collection = collections[collectionName as keyof typeof collections]
  const isIndex = name === collectionName && !!collection
  const item = props.item
  const canonical = name === 'Home' ? home : name === 'About' ? about : collection && item && !isIndex ? collection.link(item.slug) : collection ? pageURL(collection.url, props.currentPage ?? 1) : home
  const absolute = (url: string) => {
    try { return new URL(url, site).href } catch { return url }
  }
  const seoDescription = isIndex ? descriptions[collectionName as keyof typeof descriptions] : description
  const metaImage = item?.metaImageLink?.trim()
  const cover = item?.imageLink?.trim()
  const image = metaImage || cover || portrait
  const imageAlt = metaImage ? `${item?.title} social image` : cover ? `${item?.title} cover image` : 'Portrait of Morten Vistisen'
  const personID = `${site}#person`
  const organizationID = 'https://mbvlabs.com/#organization'
  const websiteID = `${site}#website`
  const webpageID = `${canonical}#webpage`
  const webpage: Node = {
    '@type': 'WebPage', '@id': webpageID, url: canonical, name: title.replace(/ - Morten Vistisen$/, ''),
    description: seoDescription, isPartOf: ref(websiteID), author: ref(personID), inLanguage: 'en-US',
    primaryImageOfPage: { '@type': 'ImageObject', url: absolute(image) },
  }
  const graph: Node[] = [
    { '@type': 'Person', '@id': personID, name: 'Morten Vistisen', url: site, image: portrait, email: 'blog@mortenvistisen.com', jobTitle: 'Software Engineer', description: 'Danish software engineer and writer living in Spain, focused on Go, distributed systems, and practical software.', sameAs: ['https://x.com/mbvisti', 'https://github.com/mbvisti', 'https://www.linkedin.com/in/mortenvistisen'], knowsAbout: ['Go', 'Distributed systems', 'Web development', 'Software architecture', 'Bootstrapping'], ...(name === 'Home' ? { affiliation: ref(organizationID) } : {}) },
    { '@type': 'WebSite', '@id': websiteID, name: 'Morten Vistisen', url: site, description: 'Writing, projects, and field notes from software engineer Morten Vistisen.', inLanguage: 'en-US', author: ref(personID), publisher: ref(personID) },
    webpage,
  ]
  const breadcrumbs: [string, string][] = [['Home', home]]
  if (name === 'Home') {
    Object.assign(webpage, { '@type': 'ProfilePage', mainEntity: ref(personID) })
    graph.push({ '@type': 'Organization', '@id': organizationID, name: 'MBV Labs', url: 'https://mbvlabs.com' })
  }
  if (name === 'About') {
    Object.assign(webpage, { '@type': 'AboutPage', mainEntity: ref(personID) })
    breadcrumbs.push(['About', about])
  } else if (collection) {
    breadcrumbs.push([collection.label, collection.url])
    if (isIndex) {
      Object.assign(webpage, { '@type': 'CollectionPage', name: collection.name, description: collection.description })
      const items = props.items ?? []
      if (items.length) graph.push({
        '@type': 'ItemList', '@id': `${canonical}#item-list`, name: collection.name,
        itemListElement: items.map((entry, index) => {
          const desc = 'excerpt' in entry ? entry.excerpt : 'description' in entry ? entry.description : entry.metaDescription
          return { '@type': 'ListItem', position: index + 1, url: collection.link(entry.slug), name: entry.title, ...(desc ? { description: desc } : {}), ...(entry.imageLink?.trim() ? { image: absolute(entry.imageLink.trim()) } : {}) }
        }),
      })
    } else if (item) {
      breadcrumbs.push([item.title, canonical])
      if (name === 'Project') {
        const project = item as PublicProject
        const softwareProduct = project.slug === 'andurel' || project.slug === 'deploy-crate'
        graph.push({ '@type': softwareProduct ? ['Product', 'SoftwareApplication'] : 'CreativeWork', '@id': `${canonical}#project`, name: project.title, description: project.description, url: canonical, creator: ref(personID), publisher: ref(personID), ...(cover ? { image: absolute(cover) } : {}), ...(project.projectUrl ? { sameAs: project.projectUrl } : {}), ...(project.startedAt ? { dateCreated: project.startedAt } : {}), ...(project.updatedAt ? { dateModified: project.updatedAt } : {}) })
      } else {
        const post = item as PublicPost | PublicNewsletter
        const published = 'firstPublishedAt' in post ? post.firstPublishedAt : post.releasedAt
        graph.push({ '@type': 'BlogPosting', '@id': `${canonical}#article`, headline: post.title, description: seoDescription, url: canonical, mainEntityOfPage: ref(webpageID), author: ref(personID), publisher: ref(personID), ...(name === 'Post' ? { keywords: (props.tags ?? []).map(tag => tag.title) } : {}), ...(cover ? { image: absolute(cover) } : {}), ...(published ? { datePublished: published } : {}), ...(post.updatedAt ? { dateModified: post.updatedAt } : {}) })
      }
    }
  }
  if (breadcrumbs.length > 1) graph.push({ '@type': 'BreadcrumbList', '@id': `${canonical}#breadcrumb`, itemListElement: breadcrumbs.map(([label, url], index) => ({ '@type': 'ListItem', position: index + 1, name: label, item: url })) })
  // A literal '<' in JSON embedded in HTML can terminate the script element.
  const json = JSON.stringify({ '@context': 'https://schema.org', '@graph': graph }).replace(/</g, '\\u003c')
  const current = props.currentPage ?? 1
  const total = props.totalPages ?? 1
  return <Head title={title}>
    <meta name="description" content={seoDescription} />
    <link rel="canonical" href={canonical} />
    <link rel="alternate" type="application/rss+xml" title="Morten Vistisen RSS Feed" href={absolute('/rss.xml')} />
    {isIndex && current > 1 && <link rel="prev" href={pageURL(collection.url, current - 1)} />}
    {isIndex && current < total && <link rel="next" href={pageURL(collection.url, current + 1)} />}
    <meta property="og:type" content={name === 'Post' || name === 'Newsletter' ? 'article' : 'website'} />
    <meta property="og:title" content={title} />
    <meta property="og:description" content={seoDescription} />
    <meta property="og:url" content={canonical} />
    <meta property="og:site_name" content="Morten Vistisen" />
    <meta property="og:locale" content="en_US" />
    <meta property="og:image" content={image} />
    <meta property="og:image:alt" content={imageAlt} />
    <meta name="twitter:card" content="summary_large_image" />
    <meta name="twitter:creator" content="@mbvisti" />
    <meta name="twitter:title" content={title} />
    <meta name="twitter:description" content={seoDescription} />
    <meta name="twitter:image" content={image} />
    <link rel="icon" type="image/x-icon" href="https://media.andurel.com/favicon/favicon.ico" />
    <link rel="icon" type="image/png" sizes="16x16" href="https://media.andurel.com/favicon/favicon-16x16.png" />
    <link rel="icon" type="image/png" sizes="32x32" href="https://media.andurel.com/favicon/favicon-32x32.png" />
    <link rel="apple-touch-icon" sizes="180x180" href="https://media.andurel.com/favicon/apple-touch-icon.png" />
    <link rel="icon" type="image/png" sizes="192x192" href="https://media.andurel.com/favicon/android-chrome-192x192.png" />
    <link rel="icon" type="image/png" sizes="512x512" href="https://media.andurel.com/favicon/android-chrome-512x512.png" />
    <link rel="manifest" href="https://media.andurel.com/favicon/site.webmanifest" />
    <script id="schema-org" type="application/ld+json" dangerouslySetInnerHTML={{ __html: json }} />
  </Head>
}
