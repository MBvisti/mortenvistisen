import '../../css/base.css'

import { createRoot, hydrateRoot } from 'react-dom/client'
import { createInertiaApp } from '@inertiajs/react'
import { configureRouteHosts } from './routes'
import { pageWithLayout, type PageModule } from './resolve'

type PageProps = {
  [key: string]: unknown
}

const pages = import.meta.glob<PageModule>('./Pages/**/*.tsx')

createInertiaApp<PageProps>({
  async resolve(name) {
    const load = pages[`./Pages/${name}.tsx`]
    if (!load) throw new Error(`Unknown Inertia page: ${name}`)
    if (name.startsWith('Admin/')) {
      const [page, { default: AdminLayout }] = await Promise.all([
        load(),
        import('./Layouts/AdminLayout'),
      ])
      return pageWithLayout(name, page, AdminLayout)
    }
    return pageWithLayout(name, await load())
  },
  setup({ el, App, props }) {
    configureRouteHosts(
      (props.initialPage.props.hosts ?? {}) as Record<string, string>,
    )
    const app = <App {...props} />
    if (el.dataset.serverRendered === 'true') {
      hydrateRoot(el, app)
    } else {
      createRoot(el).render(app)
    }
  },
})
