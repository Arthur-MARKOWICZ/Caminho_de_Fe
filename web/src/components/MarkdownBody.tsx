import Markdown from 'react-markdown'
import rehypeSanitize from 'rehype-sanitize'

import { cn } from '@/lib/utils'

type MarkdownBodyProps = {
  markdown: string
  className?: string
}

// MarkdownBody renders package Markdown as sanitized, readable text.
export function MarkdownBody({ markdown, className }: MarkdownBodyProps) {
  return (
    <div className={cn('lesson-body space-y-4 text-base leading-relaxed', className)}>
      <Markdown rehypePlugins={[rehypeSanitize]}>{markdown}</Markdown>
    </div>
  )
}
