import { EditorialBlock } from '@/components/EditorialBlock'
import { MarkdownBody } from '@/components/MarkdownBody'
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import type { Editorial } from '@/lib/api'
import type { ReactNode } from 'react'

type LessonArticleProps = {
  title: string
  bodyMarkdown: string
  subtitle?: string
  editorial?: Editorial
  action?: ReactNode
}

export function LessonArticle({
  title,
  bodyMarkdown,
  subtitle,
  editorial,
  action,
}: LessonArticleProps) {
  return (
    <Card>
      <CardHeader>
        {subtitle ? (
          <p className="text-sm font-medium text-muted-foreground">{subtitle}</p>
        ) : null}
        <div className="flex items-start justify-between gap-3">
          <CardTitle className="font-heading text-3xl leading-tight tracking-tight">
            {title}
          </CardTitle>
          {action}
        </div>
        {editorial ? <EditorialBlock editorial={editorial} /> : null}
      </CardHeader>
      <CardContent>
        <article>
          <MarkdownBody markdown={bodyMarkdown} />
        </article>
      </CardContent>
    </Card>
  )
}
