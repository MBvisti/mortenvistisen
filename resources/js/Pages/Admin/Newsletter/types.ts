import type { NewsletterItem, NewsletterPayload, EditorialValidationRule, EditorialPagination } from '@/types/payloads'

export type { NewsletterItem }
export type NewsletterFormData = NewsletterPayload & { cover: File | null; metaImage: File | null }
export type NewsletterValidationRules = Record<string, EditorialValidationRule[]>
export type NewsletterPagination = EditorialPagination

export function toNewsletterMultipartData(data: NewsletterFormData) {
  const { cover, metaImage, ...payload } = data

  return {
    payload: JSON.stringify(payload),
    cover,
    metaImage,
  }
}

const dateFormatter = new Intl.DateTimeFormat('en', {
  day: 'numeric',
  month: 'short',
  year: 'numeric',
})

export function formatNewsletterDate(value: string, fallback = 'Not set') {
  if (!value) {
    return fallback
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) {
    return fallback
  }

  return dateFormatter.format(date)
}
