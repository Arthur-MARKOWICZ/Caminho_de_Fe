import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import type { XPProgress } from '@/lib/api'

// LevelCard shows study progress as a plain level number and XP. Levels have
// no names: XP measures study, not spiritual merit.
export function LevelCard({ xp }: { xp: XPProgress }) {
  const span = xp.nextLevelAt - xp.levelStart
  const done = xp.total - xp.levelStart
  const missing = xp.nextLevelAt - xp.total

  return (
    <Card>
      <CardHeader>
        <CardTitle className="font-heading text-lg">
          Nível {xp.level} · {xp.total} XP
        </CardTitle>
      </CardHeader>
      <CardContent className="space-y-2">
        <progress
          className="h-2 w-full overflow-hidden rounded-full [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-primary"
          max={span}
          value={done}
          aria-label={`Progresso até o Nível ${xp.level + 1}`}
        />
        <p className="text-sm text-muted-foreground">
          Faltam {missing} XP para o Nível {xp.level + 1}. XP (pontos de experiência) mede
          só o seu progresso de estudo: você ganha ao concluir lições e ao melhorar sua nota
          nos quizzes.
        </p>
      </CardContent>
    </Card>
  )
}
