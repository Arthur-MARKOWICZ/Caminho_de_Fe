# 02e: Conteúdo no PostgreSQL

**What to build:** O conteúdo educacional passa a morar no PostgreSQL, com histórico de versões. O Content Runtime lê do banco e recarrega sem reiniciar o servidor. `content/` vira a carga inicial (seed) e um comando exporta o conteúdo publicado de volta para arquivos. Para o público nada muda: as rotas devolvem exatamente o mesmo de antes.

**Parent:** 02 — Telas de administração, gestão de conteúdo e CMS

**Blocked by:** 01a — Papel de administrador (só pela ordem de entrega; tecnicamente depende apenas da 16, já feita)

**Status:** em andamento: change OpenSpec `conteudo-no-postgresql`

**Ajustes feitos na change (2026-11-26):**
- O estado explícito de publicação por item (`draft`, `in_review`, `published`, `unpublished`) e os critérios editoriais como pré-condição para publicar passam para a 02f: mudariam o que a API pública devolve. Aqui cada item só tem uma versão publicada ou nenhuma, e o status editorial continua derivado como hoje.
- A autoria das versões (coluna de autor) também vai para a 02f, porque a tabela `learner` ainda não existe; aqui a versão só registra a origem (`seed` ou `replace`).
- Entra `content seed --replace` como ponte até a 02f: versão nova só para o que mudou, despublica o que sumiu, mantém o histórico. O servidor recarrega com `SIGHUP`.

**Esta é a subissue mais arriscada:** troca a fonte de dados do Content Runtime inteiro. Os testes de contrato atuais são a rede de proteção.

## Modelo
- [ ] Tabelas para trilhas/cursos/módulos (catálogo), lições, quizzes, termos do glossário, entradas e categorias da biblioteca, eventos da linha do tempo e referências
- [ ] Cada item tem um id estável e versões: a versão publicada (a que o público vê) e no máximo um rascunho em andamento; versões antigas ficam guardadas com autor e data
- [ ] Estado explícito de publicação por item: `draft`, `in_review`, `published`, `unpublished`. Os critérios editoriais de hoje (`editorial.go`: classificação, datas, ao menos uma referência) viram pré-condição para publicar, não o próprio status
- [ ] Validação igual à do boot (ids únicos, referências cruzadas, quiz ligado à lição) reaproveitada como função, para a 02f usar antes de salvar e publicar

## Runtime
- [ ] O Content Runtime monta o conteúdo publicado a partir do banco, no boot e quando receber um aviso de publicação
- [ ] Recarga a quente: montar o novo conteúdo inteiro, validar e só então trocar o ponteiro atômico (quem está lendo nunca vê um estado pela metade); se a validação falhar, mantém o anterior
- [ ] Um único processo por enquanto; registrar como limitação o aviso entre várias instâncias (ex.: `LISTEN/NOTIFY`) para quando houver mais de uma

## Seed e export
- [ ] Comando `content seed --dir content/`: importa o pacote num banco vazio, mantendo o status editorial que cada item tem hoje; recusa rodar se já houver conteúdo
- [ ] Comando `content export --dir <saida>`: gera `.md`/`.yaml` no formato atual a partir do conteúdo publicado (só banco → arquivo)
- [ ] Teste de ida e volta: `seed` de `content/` seguido de `export` reproduz os arquivos (ou difere só em formatação documentada)

## Documentação
- [ ] `stack_tecnologica.md`: tirar "CMS online" da lista de fora do acordo e registrar a decisão
- [ ] README: como popular o banco no desenvolvimento e em produção; backup do conteúdo coberto pela issue 05

## Testes
- [ ] Os testes de contrato das rotas públicas passam sem mudança com o conteúdo vindo do banco
- [ ] Rascunho, item em revisão e item despublicado nunca aparecem nas rotas públicas
- [ ] A recarga não interrompe leituras em andamento e recusa um conteúdo inválido
