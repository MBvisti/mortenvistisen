import type { ComponentType, ReactNode } from 'react'
import type { ResolvedComponent } from '@inertiajs/react'

export type PageModule = { default: ResolvedComponent }

export function pageWithLayout(
  name: string,
  module: PageModule,
  AdminLayout?: ComponentType<{ children: ReactNode }>,
) {
  const page = module.default
  if (name.startsWith('Admin/') && AdminLayout) {
    page.layout = (content: ReactNode) => <AdminLayout>{content}</AdminLayout>
  }
  return page
}
