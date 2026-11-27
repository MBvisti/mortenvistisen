import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createInertiaApp } from '@inertiajs/react'
import { createElement } from 'react'
import { renderToString } from 'react-dom/server'
import { configureRouteHosts, routes } from '../../routes'
import Login from './Login'

configureRouteHosts({ primary: 'https://mortenvistisen.com', admin: 'https://admin.mortenvistisen.com' })

test('admin helpers use the admin host without a path prefix', () => {
  assert.equal(routes.adminDashboardIndex(), 'https://admin.mortenvistisen.com/')
  assert.equal(routes.adminArticleIndex.path(), '/articles')
  assert.equal(routes.adminSessionCreate.path(), '/sign-in')
  assert.equal(routes.adminSessionDestroy.path(), '/sign-out')
})

test('admin sign-in links to the public site and password reset, not registration', async () => {
  const result = await createInertiaApp({
    page: { component: 'Auth/Login', props: { admin: true, errors: {} }, url: '/sign-in', version: null, rescuedProps: [], flash: {}, rememberedState: {} },
    render: renderToString,
    resolve: () => Login,
    setup: ({ App, props }) => createElement(App, props),
  })
  assert.match(result.body, /Admin sign in/)
  assert.match(result.body, /href="https:\/\/mortenvistisen\.com\/"/)
  assert.match(result.body, /href="https:\/\/mortenvistisen\.com\/users\/password\/new"/)
  assert.doesNotMatch(result.body, /sign-up/)
})
