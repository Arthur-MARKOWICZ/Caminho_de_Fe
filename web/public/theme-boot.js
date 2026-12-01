// Aplica o tema antes do primeiro desenho (ver src/lib/theme.ts).
(function () {
  var theme
  try {
    theme = localStorage.getItem('caminhos-tema')
  } catch (e) {}
  if (theme !== 'light' && theme !== 'dark') {
    theme = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }
  if (theme === 'dark') document.documentElement.classList.add('dark')
})()
