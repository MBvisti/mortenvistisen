import type { ProjectItem, ProjectPayload, EditorialValidationRule } from '@/types/payloads'

export type { ProjectItem }
export type ProjectFormData = ProjectPayload & { cover: File | null; metaImage: File | null }
export type ProjectValidationRules = Record<string, EditorialValidationRule[]>

export function toProjectMultipartData(data: ProjectFormData) {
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

export function formatProjectDate(value: string, fallback = 'Not set') {
  if (!value) {
    return fallback
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) {
    return fallback
  }

  return dateFormatter.format(date)
}

export function projectDateInputValue(value: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  if (Number.isNaN(date.getTime()) || date.getUTCFullYear() <= 1) {
    return ''
  }

  return value.slice(0, 10)
}
