import Markdown from 'react-markdown'
import rehypeSanitize from 'rehype-sanitize'

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from '@/components/ui/card'

type LessonArticleProps = {
  title: string
  bodyMarkdown: string
}

export function LessonArticle({ title, bodyMarkdown }: LessonArticleProps) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="font-heading text-3xl leading-tight tracking-tight">
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <article className="lesson-body space-y-4 text-base leading-relaxed">
          <Markdown rehypePlugins={[rehypeSanitize]}>{bodyMarkdown}</Markdown>
        </article>
      </CardContent>
    </Card>
  )
}
