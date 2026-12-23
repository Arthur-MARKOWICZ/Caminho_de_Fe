# Paridade entre web e Android

**Regra:** o app Android (`android/`) e a web (`web/`) têm as mesmas funcionalidades de aprendiz. A paridade **deve sempre ser mantida**, a menos que seja dito de forma clara e explícita que determinada mudança **não** deve ser espelhada.

## O que isso significa

- Funcionalidade nova ou alterada na web (rota, tela, fluxo, regra de negócio visível ao aprendiz) exige a mesma mudança no Android, e vice-versa. Os dois lados entram na mesma change do OpenSpec, ou a change registra qual issue/change cobre o outro lado.
- Sem instrução em contrário, o silêncio significa **manter a paridade**. Quem quiser quebrá-la precisa dizer, na issue, na change ou na conversa, algo como "só na web" ou "não precisa no Android". Essa decisão fica registrada no `proposal.md` da change.
- O contrato `openapi/openapi.yaml` é a fonte comum: o Android consome os mesmos endpoints. Só mudanças aditivas; o cliente tolera campos novos.

## Fora da paridade (decidido na issue 76)

- **Admin** continua só na web. Contas admin veem a experiência normal de aprendiz no app.
- **Privacidade** abre `/privacidade` no navegador, em vez de ter tela nativa.
- **Só na v1** (a revisitar): celular em retrato, sem layout de tablet/paisagem, sem deep links, sem offline.

Qualquer outra diferença deve ser tratada como lacuna de paridade, não como decisão.

## Como verificar

- Ao propor ou revisar uma change que toca o fluxo de aprendiz, confira se o outro cliente foi coberto ou se há exceção explícita registrada.
- O checklist rota-web → tela-Android (entregue na change 3 da issue 76) é o inventário de referência; atualize-o junto com qualquer rota nova.

## Checklist rota-web → tela-Android

Inventário de `web/src/App.tsx`. Uma rota nova da web sem linha aqui é lacuna de paridade. As telas de conteúdo abrem dentro da pilha da aba que as abriu.

| Rota web | Tela Android |
|---|---|
| `/` | Início (aba Início) |
| `/entrar` | Entrar |
| `/criar-conta` | Criar conta |
| `/revisar` | Revisar (aba) |
| `/favoritos` | Favoritos (aba) |
| `/privacidade` | Exceção: abre a página do site no navegador (link "Privacidade" na Conta e no rodapé do Início) |
| `/busca` | Busca (aba) |
| `/biblioteca` | Biblioteca (aba) |
| `/biblioteca/:entryId` | Verbete |
| `/glossario/:termId?` | Glossário (abre e expande o termo, quando há id) |
| `/linha-do-tempo` | Linha do tempo |
| `/linha-do-tempo/:eventId` | Acontecimento |
| `/oracoes` | Orações |
| `/oracoes/:prayerId` | Oração |
| `/santos` | Santos (lista com filtro pelo nome) |
| `/santos/:saintId` | Santo |
| `/pecados-capitais` | Pecados capitais (ordem tradicional), na Biblioteca |
| `/pecados-capitais/:sinId` | Pecado capital: ensino e, à parte, sugestões práticas (nada é marcado nem guardado) |
| `/devocoes` | Devoções (lista) |
| `/devocoes/:devotionId` | Devoção com o guia passo a passo (grupo do dia pelo aparelho; mostra título e referência de cada mistério; nada é guardado) |
| `/virtudes` | Virtudes (cardeais e teologais) |
| `/virtudes/:virtueId` | Virtude: ensino e, à parte, sugestões práticas (nada é marcado nem guardado) |
| `/trilhas/:trailId` | Trilha |
| `/trilhas/:trailId/cursos/:courseId` | Curso |
| `/trilhas/:trailId/cursos/:courseId/modulos/:moduleId` | Módulo |
| `/trilhas/:trailId/cursos/:courseId/modulos/:moduleId/licoes/:lessonId` | Lição |
| `/trilhas/:trailId/cursos/:courseId/modulos/:moduleId/licoes/:lessonId/quiz` | Quiz e resultado |
| `/admin/*` | Exceção: só na web (decidido na issue 76) |
| `*` | "Página não encontrada" (qualquer caminho interno desconhecido) |

Lacunas conhecidas (a registrar em change própria): "Reportar um problema" não existe para orações na web nem no contrato (`ReportKind` não tem oração), então o app também não oferece; a faixa de séculos da Linha do tempo e o histórico de tentativas do quiz ("Suas tentativas") ainda não têm equivalente no app.
