import Markdown from 'react-markdown'
import rehypeSanitize from 'rehype-sanitize'

import { cn } from '@/lib/utils'

type MarkdownBodyProps = {
  markdown: string
  className?: string
  // variant 'article' shapes a lesson-like text (DESIGN.md › Seção de lição):
  // the opening paragraph becomes the Lead, each `##` gets a numeral
  // (01, 02…) and a "Para guardar" section becomes a summary block.
  variant?: 'plain' | 'article'
  // omitTitle drops a leading `#` heading equal to it (ignoring spaces and
  // case), so the page title is not shown twice.
  omitTitle?: string
}

// MarkdownBody renders package Markdown as sanitized, readable text.
export function MarkdownBody({
  markdown,
  className,
  variant = 'plain',
  omitTitle,
}: MarkdownBodyProps) {
  return (
    <div
      className={cn(
        'lesson-body space-y-4',
        variant === 'article' && 'lesson-body--article',
        className,
      )}
    >
      <Markdown
        rehypePlugins={[
          rehypeSanitize,
          [rehypeLessonShape, { omitTitle, article: variant === 'article' }],
        ]}
      >
        {markdown}
      </Markdown>
    </div>
  )
}

// Minimal shape of the hast nodes the plugin touches.
type HastNode = {
  type: string
  tagName?: string
  value?: string
  properties?: Record<string, unknown>
  children?: HastNode[]
}

const SUMMARY_HEADING = 'Para guardar'

// normalizeHeading compares headings ignoring spacing and case.
function normalizeHeading(text: string): string {
  return text.normalize('NFC').replace(/\s+/g, ' ').trim().toLocaleLowerCase('pt-BR')
}

function textOf(node: HastNode): string {
  if (node.type === 'text') {
    return node.value ?? ''
  }
  return (node.children ?? []).map(textOf).join('')
}

function isElement(node: HastNode, tagName?: string): boolean {
  return node.type === 'element' && (tagName === undefined || node.tagName === tagName)
}

function addClass(node: HastNode, className: string) {
  const current = node.properties?.className
  const list = Array.isArray(current) ? current : current ? [String(current)] : []
  node.properties = { ...node.properties, className: [...list, className] }
}

// rehypeLessonShape runs after sanitizing, so the classes it adds survive.
function rehypeLessonShape(options: { omitTitle?: string; article?: boolean }) {
  return (tree: HastNode) => {
    let children = tree.children ?? []

    const first = children.findIndex((node) => isElement(node))
    if (
      options.omitTitle !== undefined &&
      first >= 0 &&
      isElement(children[first], 'h1') &&
      normalizeHeading(textOf(children[first])) === normalizeHeading(options.omitTitle)
    ) {
      children = children.filter((_, index) => index !== first)
    }

    if (!options.article) {
      tree.children = children
      return
    }

    const shaped: HastNode[] = []
    let sectionNumber = 0
    let summary: HastNode | undefined
    let seenHeading = false
    for (const node of children) {
      const isHeading = isElement(node, 'h1') || isElement(node, 'h2')
      if (isHeading) {
        summary = undefined
      }
      if (summary) {
        summary.children?.push(node)
        continue
      }
      if (isElement(node, 'h2')) {
        seenHeading = true
        if (normalizeHeading(textOf(node)) === normalizeHeading(SUMMARY_HEADING)) {
          addClass(node, 'lesson-summary-title')
          summary = {
            type: 'element',
            tagName: 'section',
            properties: { className: ['lesson-summary'] },
            children: [node],
          }
          shaped.push(summary)
          continue
        }
        sectionNumber += 1
        addClass(node, 'lesson-section')
        node.children = [
          {
            type: 'element',
            tagName: 'span',
            properties: { className: ['lesson-section-number'], ariaHidden: 'true' },
            children: [{ type: 'text', value: String(sectionNumber).padStart(2, '0') }],
          },
          { type: 'element', tagName: 'span', properties: {}, children: node.children ?? [] },
        ]
      } else if (isElement(node, 'h1')) {
        seenHeading = true
      } else if (!seenHeading && isElement(node, 'p') && !shaped.some((n) => isElement(n))) {
        addClass(node, 'lesson-lead')
      }
      shaped.push(node)
    }
    tree.children = shaped
  }
}
