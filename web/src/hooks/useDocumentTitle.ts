import { useEffect } from 'react'

export const SITE_NAME = 'Caminhos da Fé'

type TitlePart = string | null | undefined | false

// documentTitle joins the parts that are present: "Quiz: X · Trilha · Caminhos da Fé".
export function documentTitle(...parts: TitlePart[]): string {
  return [...parts.filter((part): part is string => Boolean(part)), SITE_NAME].join(' · ')
}

// useDocumentTitle sets document.title to "<partes> · Caminhos da Fé",
// most specific part first. Parts still loading (undefined) are skipped,
// so the title fills in as data arrives.
//
//   useDocumentTitle(lesson?.title, trail?.title)
export function useDocumentTitle(...parts: TitlePart[]): void {
  const title = documentTitle(...parts)
  useEffect(() => {
    document.title = title
  }, [title])
}
