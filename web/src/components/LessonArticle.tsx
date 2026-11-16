import { EditorialBlock } from '@/components/EditorialBlock'
import { MarkdownBody } from '@/components/MarkdownBody'
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'
import type { Editorial } from '@/lib/api'

type LessonArticleProps = {
  title: string
  bodyMarkdown: string
  subtitle?: string
  editorial?: Editorial
}

export function LessonArticle({ title, bodyMarkdown, subtitle, editorial }: LessonArticleProps) {
  return (
    <Card>
      <CardHeader>
        {subtitle ? (
          <p className="text-sm font-medium text-muted-foreground">{subtitle}</p>
        ) : null}
        <CardTitle className="font-heading text-3xl leading-tight tracking-tight">
          {title}
        </CardTitle>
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
