import type { ArticleItem, ArticlePayload, EditorialValidationRule, EditorialPagination, EditorialFilters } from '@/types/payloads'

export type { ArticleItem }
export type ArticleFormData = Omit<ArticlePayload, 'tagIds' | 'newTags'> & { tagIds: number[]; newTags: string[]; cover: File | null; metaImage: File | null }
export type ArticleValidationRules = Record<string, EditorialValidationRule[]>
export type ArticlePagination = EditorialPagination
export type ArticleFilters = EditorialFilters

export function toArticleMultipartData(data: ArticleFormData) {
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

export function formatArticleDate(value: string, fallback = 'Not set') {
  if (!value) {
    return fallback
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) {
    return fallback
  }

  return dateFormatter.format(date)
}

export function articleDateInputValue(value: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) {
    return ''
  }

  return value.slice(0, 10)
}
