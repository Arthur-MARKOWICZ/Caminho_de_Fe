# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Do iniciante curioso, sem formação teológica, ao católico que quer estudo sério. O design precisa acolher quem chega sem vocabulário e, ao mesmo tempo, sustentar leitura longa, referências e história para quem aprofunda. Também jovens e pessoas em preparação para sacramentos (catequese). Uso em celular e desktop com o mesmo peso.

## Product Purpose

Plataforma educacional que ensina o Catolicismo de forma organizada e progressiva: trilhas → cursos → módulos → lições, com quiz por lição, biblioteca, glossário, linha do tempo histórica, orações tradicionais da Igreja, santos mais conhecidos, devoções (guia da forma do Terço), virtudes, pecados capitais, favoritos e revisão. Sucesso é o aprendiz continuar estudando e entender a conexão entre história e ensinamento.

## Positioning

Não é biblioteca digital nem app de devoção: é um percurso de estudo com política editorial explícita. As orações tradicionais (Pai-Nosso, Ave-Maria, Credo e outras) entram como material de estudo, com texto, origem quando há fonte aprovada e referências, não como espaço de oração guiada. Os santos mais conhecidos entram também como material de estudo: uma página por santo diz quem foi, quando viveu, do que é conhecido, seu patronato, a vida (só o que as fontes aprovadas sustentam como história), a tradição e as lendas em bloco à parte, e as obras e a oração associada apenas citadas e descritas, nunca copiadas. As devoções (hoje só o Terço) entram como um guia que ensina a forma da oração: qual oração em cada conta, quantas vezes, e qual mistério e passagem da Bíblia (só a referência) em cada dezena, com o conjunto de mistérios do dia da semana pré-selecionado e a escolha de outro. O guia reaproveita o texto das orações do pacote e é material de estudo, não um app de devoção: não guarda onde você parou, não envia lembretes, não tem sequência de dias nem pontos. As virtudes (cardeais e teologais) entram como material de estudo: cada página diz o que a Igreja ensina e, à parte e rotuladas como sugestões práticas, formas de viver a virtude no dia a dia, o que se opõe a ela, um propósito da semana e perguntas de exame de consciência. A seção não acompanha nada: o propósito é só texto, nada é marcado, registrado ou guardado, e não há pontos. Os sete pecados capitais entram também como material de estudo (`/pecados-capitais` e `/pecados-capitais/:id`): cada página explica o vício, separa a tentação do pecado, apresenta a virtude oposta e, rotulados como sugestões práticas, exemplos do dia a dia, passos para combater e perguntas de exame de consciência. Não há acompanhamento: nada é marcado nem guardado. Não há calendário litúrgico nem "santo do dia". Cada conteúdo declara sua natureza (doutrina, histórico, interpretativo) e traz referências (Bíblia, Catecismo, documentos oficiais), com metadados de revisão.

## Operating Context

MVP local: SPA Vite + React + TypeScript (Tailwind v4, shadcn/ui) servida por um processo Go com SQLite local. Conteúdo editorial em `content/` (catálogo YAML, lições Markdown, quizzes YAML, glossário, biblioteca, linha do tempo, orações, santos, devoções, virtudes, pecados capitais).

## Capabilities and Constraints

- Rotas: home (continuar, nível/XP, trilhas), trilha, curso, módulo, lição, quiz, revisão, favoritos, biblioteca e entrada, glossário, linha do tempo e evento, orações e oração, santos e santo, devoções e devoção (com o guia), virtudes e virtude, pecados capitais e pecado capital.
- Selo de natureza editorial (NatureBadge), bloco editorial e lista de referências por conteúdo.
- XP e níveis locais; gamificação deve ser discreta, o estudo vem primeiro.
- Light e dark mode obrigatórios.
- Interface em português do Brasil.

## Brand Commitments

Nome: Caminhos da Fé. Sem logo ou identidade visual definidos. O usuário pediu explicitamente que o design não pareça feito por IA.

## Evidence on Hand

Conteúdo real do MVP em `content/` (lições, glossário com ~30 termos, biblioteca, linha do tempo, quizzes). Não há depoimentos, números de usuários ou imagens próprias; não inventar.

## Product Principles

1. Clareza antes de ornamento: quem não sabe nada precisa entender.
2. Fonte visível: toda afirmação mostra de onde vem e qual sua natureza.
3. Profundidade disponível, nunca imposta.
4. Progresso como companhia discreta, não como jogo.

## Accessibility & Inclusion

Leitura longa confortável em ambos os temas; contraste WCAG AA no mínimo; público de todas as idades.
