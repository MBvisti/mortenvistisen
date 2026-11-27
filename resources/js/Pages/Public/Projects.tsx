import { routes } from '../../routes'
import { ProjectCard } from './components'
import Index from './Index'
import type { PublicProjectsProps } from '../../types/payloads'
export default function Projects({ items: pageItems, currentPage, totalPages }: PublicProjectsProps) { const items = pageItems ?? []; return <Index label="Projects" title="Products and experiments." description="Practical software, independent products, and ideas tested in public." pageTitle="Software Projects and Experiments | Morten Vistisen" path={routes.projectIndex.path()} currentPage={currentPage} totalPages={totalPages} empty="No published projects are online yet." hasItems={items.length > 0}>{items.map(item => <ProjectCard key={item.slug} item={item} />)}</Index> }
