/**
 * LevelArc — o arco do nível (DESIGN.md › Shapes): anel de 10px que mostra a
 * fração do caminho até o próximo nível. Trilho em fio fino, arco em sinal,
 * começando no topo e seguindo no sentido horário.
 *
 * Props
 * - fraction: number — 0..1 (valores fora do intervalo são limitados).
 * - size?: number — lado em px (padrão 110).
 * - className?: string
 *
 * Decorativo (aria-hidden): o texto "97/100 XP · falta 3" ao lado é que
 * informa o progresso.
 */
import { cn } from '@/lib/utils'

const STROKE = 10

export function LevelArc({
  fraction,
  size = 110,
  className,
}: {
  fraction: number
  size?: number
  className?: string
}) {
  const clamped = Number.isFinite(fraction) ? Math.min(Math.max(fraction, 0), 1) : 0
  const radius = (size - STROKE) / 2
  const circumference = 2 * Math.PI * radius
  const center = size / 2

  return (
    <svg
      aria-hidden="true"
      width={size}
      height={size}
      viewBox={`0 0 ${size} ${size}`}
      className={cn('shrink-0', className)}
      data-fraction={clamped}
    >
      <circle
        cx={center}
        cy={center}
        r={radius}
        fill="none"
        strokeWidth={STROKE}
        className="stroke-border"
      />
      {clamped > 0 ? (
        <circle
          cx={center}
          cy={center}
          r={radius}
          fill="none"
          strokeWidth={STROKE}
          strokeDasharray={`${clamped * circumference} ${circumference}`}
          transform={`rotate(-90 ${center} ${center})`}
          className="stroke-primary"
        />
      ) : null}
    </svg>
  )
}
