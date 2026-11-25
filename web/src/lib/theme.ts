// Tema claro / escuro (Azul-Noite). A classe `.dark` no <html> liga o tema
// escuro. Sem escolha guardada, vale `prefers-color-scheme`. O script inline
// de web/index.html aplica o tema antes do primeiro desenho (sem piscar) e
// usa a mesma chave.
export type Theme = 'light' | 'dark'

export const THEME_STORAGE_KEY = 'caminhos-tema'

export function storedTheme(): Theme | undefined {
  try {
    const value = window.localStorage.getItem(THEME_STORAGE_KEY)
    return value === 'light' || value === 'dark' ? value : undefined
  } catch {
    return undefined
  }
}

export function systemTheme(): Theme {
  return window.matchMedia?.('(prefers-color-scheme: dark)').matches
    ? 'dark'
    : 'light'
}

export function currentTheme(): Theme {
  return document.documentElement.classList.contains('dark') ? 'dark' : 'light'
}

export function applyTheme(theme: Theme): void {
  document.documentElement.classList.toggle('dark', theme === 'dark')
}

export function saveTheme(theme: Theme): void {
  try {
    window.localStorage.setItem(THEME_STORAGE_KEY, theme)
  } catch {
    // Sem localStorage (modo privado): a escolha vale só nesta visita.
  }
}

const listeners = new Set<() => void>()

// setTheme applies the theme to <html>, optionally saves it, and notifies
// every ThemeToggle on screen.
export function setTheme(theme: Theme, persist = true): void {
  applyTheme(theme)
  if (persist) {
    saveTheme(theme)
  }
  listeners.forEach((listener) => listener())
}

// subscribeTheme is the useSyncExternalStore subscriber: it also follows
// the system preference while the reader has not chosen a theme.
export function subscribeTheme(listener: () => void): () => void {
  listeners.add(listener)
  const media = window.matchMedia?.('(prefers-color-scheme: dark)')
  const onSystemChange = () => {
    if (!storedTheme()) {
      setTheme(systemTheme(), false)
    }
  }
  media?.addEventListener('change', onSystemChange)
  return () => {
    listeners.delete(listener)
    media?.removeEventListener('change', onSystemChange)
  }
}
