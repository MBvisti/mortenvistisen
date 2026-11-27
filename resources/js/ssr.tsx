import { createInertiaApp } from '@inertiajs/react'
import createServer from '@inertiajs/react/server'
import ReactDOMServer from 'react-dom/server'
import { AsyncLocalStorage } from 'node:async_hooks'
import { configureRouteHostScope, withRouteHosts } from './routes'
import AdminLayout from './Layouts/AdminLayout'
import { pageWithLayout, type PageModule } from './resolve'

const pages = import.meta.glob<PageModule>('./Pages/**/*.tsx', { eager: true })

// Route origins are per request: each render runs inside its own host context,
// so two concurrent renders for different hosts cannot share module state.
const routeHosts = new AsyncLocalStorage<Record<string, string>>()

configureRouteHostScope({
  current: () => routeHosts.getStore(),
  run: (hosts, render) => routeHosts.run(hosts, render),
})

const serverOptions = {
  host: process.env.INERTIA_SSR_HOST ?? '127.0.0.1',
  port: Number(process.env.INERTIA_SSR_PORT ?? '13714'),
}

createServer(
  page =>
    withRouteHosts((page.props.hosts ?? {}) as Record<string, string>, () =>
      createInertiaApp({
        page,
        render: ReactDOMServer.renderToString,
        resolve: (name: string) => {
          const page = pages[`./Pages/${name}.tsx`]
          if (!page) throw new Error(`Unknown Inertia page: ${name}`)
          return pageWithLayout(name, page, AdminLayout)
        },
        setup: ({ App, props }) => <App {...props} />,
      }),
    ),
  serverOptions,
)
