import type { ReactNode } from 'react'
import { routes } from '../../routes'
import { Breadcrumbs, Empty, Page, Pagination } from './components'

export default function Index({ label, title, description, pageTitle, path, currentPage, totalPages, empty, children, hasItems, before }: { label: string; title: string; description: string; pageTitle: string; path: string; currentPage: number; totalPages: number; empty: string; children: ReactNode; hasItems: boolean; before?: ReactNode }) {
  return <Page title={pageTitle}><div className="public-shell py-8 sm:py-12"><Breadcrumbs items={[[ 'Home', routes.homePage.path() ], [label]]} /><header className="my-10 max-w-5xl sm:my-14"><h1 className="public-display text-[#f2ead8]">{title}</h1><p className="mt-7 max-w-2xl text-lg leading-8 text-[#aaa393]">{description}</p></header>{before}{hasItems ? <div className="grid grid-cols-1 gap-3 md:grid-cols-2">{children}</div> : <Empty>{empty}</Empty>}<Pagination path={path} page={currentPage} total={totalPages} /></div></Page>
}
