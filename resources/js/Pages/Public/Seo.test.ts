import assert from 'node:assert/strict'
import { test } from 'node:test'
import { createElement } from 'react'
import { renderToString } from 'react-dom/server'
import { createInertiaApp } from '@inertiajs/react'
import { SocialLinks } from '../../Layouts/PublicLayout'
import { configureRouteHosts } from '../../routes'
import Seo from './Seo'

configureRouteHosts({ primary: 'https://mortenvistisen.com' })

async function graph(component: string, item?: Record<string, unknown>) {
  const result = await createInertiaApp({
    page: { component, props: { errors: {}, ...(item ? { item } : {}) }, url: '/', version: null, rescuedProps: [], flash: {}, rememberedState: {} },
    render: renderToString,
    resolve: () => () => createElement(Seo, { title: 'Test', description: 'Page description' }),
    setup: ({ App, props }) => createElement(App, props),
  })
  const json = result.head.join('').match(/<script[^>]*id="schema-org"[^>]*>(.*?)<\/script>/)?.[1]
  assert.ok(json, 'rendered JSON-LD exists')
  return JSON.parse(json)['@graph'] as Record<string, any>[]
}

test('homepage retains its person publisher and links the supported organization', async () => {
  const nodes = await graph('Public/Home')
  const person = nodes.find(node => node['@type'] === 'Person')!
  const organization = nodes.find(node => node['@type'] === 'Organization')!
  const website = nodes.find(node => node['@type'] === 'WebSite')!
  const page = nodes.find(node => node['@type'] === 'ProfilePage')!
  assert.equal(organization.name, 'MBV Labs')
  assert.equal(organization.url, 'https://mbvlabs.com')
  assert.equal(person.affiliation['@id'], organization['@id'])
  assert.equal(website.publisher['@id'], person['@id'])
  assert.equal(page.mainEntity['@id'], person['@id'])
})

test('only confirmed software projects get product markup', async () => {
  for (const slug of ['andurel', 'deploy-crate', 'other']) {
    const item = { slug, title: `Project ${slug}`, description: 'Real project description', imageLink: '/cover.png', projectUrl: 'https://example.com' }
    const nodes = await graph('Public/Project', item)
    const project = nodes.find(node => node['@id']?.endsWith('#project'))!
    assert.deepEqual(project['@type'], slug === 'other' ? 'CreativeWork' : ['Product', 'SoftwareApplication'])
    assert.equal(project.name, item.title)
    assert.equal(project.description, item.description)
    assert.equal(project.url, `https://mortenvistisen.com/projects/${slug}`)
    assert.equal(project.image, 'https://mortenvistisen.com/cover.png')
    assert.equal(project.sameAs, item.projectUrl)
    assert.ok(!('offers' in project) && !('review' in project) && !('aggregateRating' in project))
  }
})

test('public social links keep referrals and remain followable', () => {
  const html = renderToString(createElement(SocialLinks, { className: '' }))
  const externalLinks = Array.from(html.matchAll(/<a\b[^>]*href="https:\/\/[^"]+"[^>]*>/g), match => match[0])
  assert.ok(externalLinks.length > 0)
  for (const link of externalLinks) {
    assert.match(link, /\brel="noopener"/)
    assert.doesNotMatch(link, /noreferrer|nofollow/)
  }
})
