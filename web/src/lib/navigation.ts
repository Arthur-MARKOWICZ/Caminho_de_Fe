// Destinos principais, na ordem do menu (numerados 01–11 no celular).
export type NavItem = {
  to: string
  label: string
  // end: só marca como atual na rota exata (o Início).
  end?: boolean
}

export const mainNav: NavItem[] = [
  { to: '/', label: 'Início', end: true },
  { to: '/biblioteca', label: 'Biblioteca' },
  { to: '/glossario', label: 'Glossário' },
  { to: '/linha-do-tempo', label: 'Linha do tempo' },
  { to: '/oracoes', label: 'Orações' },
  { to: '/santos', label: 'Santos' },
  { to: '/pecados-capitais', label: 'Pecados capitais' },
  { to: '/devocoes', label: 'Devoções' },
  { to: '/virtudes', label: 'Virtudes' },
  { to: '/revisar', label: 'Para revisar' },
  { to: '/favoritos', label: 'Favoritos' },
]

// reviewCountLabel: "1 lição", "3 lições".
export function reviewCountLabel(count: number): string {
  return count === 1 ? '1 lição' : `${count} lições`
}
