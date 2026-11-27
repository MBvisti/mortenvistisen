import { routes } from '../../routes'
import { PostCard } from './components'
import Index from './Index'
import type { PublicPostsProps } from '../../types/payloads'
export default function Posts({ items: pageItems, currentPage, totalPages }: PublicPostsProps) { const items = pageItems ?? []; return <Index label="Posts" title="Writing from the workshop." description="Notes on Go, maintainable systems, and building useful products." pageTitle={currentPage > 1 ? `Software Engineering Articles, Page ${currentPage} | Morten Vistisen` : 'Go and Software Engineering Articles | Morten Vistisen'} path={routes.postIndex.path()} currentPage={currentPage} totalPages={totalPages} empty="No published posts are online yet." hasItems={items.length > 0}>{items.map(item => <PostCard key={item.slug} item={item} />)}</Index> }
