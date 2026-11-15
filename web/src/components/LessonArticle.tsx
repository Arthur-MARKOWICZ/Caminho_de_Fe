import { MarkdownBody } from '@/components/MarkdownBody'
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type LessonArticleProps = {
  title: string
  bodyMarkdown: string
  subtitle?: string
}

export function LessonArticle({ title, bodyMarkdown, subtitle }: LessonArticleProps) {
  return (
    <Card>
      <CardHeader>
        {subtitle ? (
          <p className="text-sm font-medium text-muted-foreground">{subtitle}</p>
        ) : null}
        <CardTitle className="font-heading text-3xl leading-tight tracking-tight">
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <article>
          <MarkdownBody markdown={bodyMarkdown} />
        </article>
      </CardContent>
    </Card>
  )
}
