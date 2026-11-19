# Correções aplicadas — G1 (Introdução + Glossário)

Data: 2026-11-18. Base: `relatorio.md`, seção 3 e tabela G1 (todas as linhas com decisão `A`), `revisor-g1.md` e `avaliador-g1.md` (a sugestão corrigida do avaliador prevaleceu em G1-02 e G1-07).

Fontes reabertas nesta sessão (todas em `vatican.va`, baixadas e lidas no HTML): CIC `p1s2cap3_683-1065_po.html` (§869, §883, §891, §892), `p2s1cap1_1076-1134_po.html` (§1131), `p1s1c2_50-141_po.html` (§86, §97); *Dei Verbum* (n. 7, 11); *Lumen Gentium* (n. 28); *Christus Dominus* (n. 20); Jubileu 2000, `ju_gp_15052000-6_it.html` (cisma da Inglaterra, 95 teses). Verificação das linhas novas ou alteradas: `auto` (reabertura própria).

D-03 (a): a página do Jubileu 2000 entrou como `tipo: outra`, e o texto não a chama de "oficial" nem de "documento da Igreja". No cabeçalho de `fontes/glossario.md`, JUB e MR ficaram marcadas como "não é ato do Magistério". Não mexi em referências `biblia` nem em citações literais do CIC na grafia de Portugal (D-01/D-02).

| id | arquivo(s):linha | o que mudou | fonte nova (se houver) |
|---|---|---|---|
| G1-01 | content/glossary/infalibilidade.md:13; fontes/glossario.md (infalibilidade #2, #3) | Recoloquei as condições do §891: o Papa, "quando proclama por um ato definitivo uma doutrina sobre fé ou costumes, como pastor e mestre supremo"; o corpo dos bispos, "quando exerce o Magistério supremo unido ao sucessor de Pedro". Atualizei os trechos de apoio do registro. | — (CIC §891, já citado) |
| G1-02 | content/quizzes/fundamentos-da-fe-crista.yaml:29; fontes/introducao.md (fundamentos #15) | O prompt mudou para "Segundo a lição, de onde vem o Símbolo de Niceia-Constantinopla?". | — |
| G1-03 | content/lessons/o-que-e-a-igreja.md:49; fontes/introducao.md (o-que-e-a-igreja #20) | "Apostólica": "Cristo a governa por meio de Pedro e dos outros apóstolos, presentes nos seus sucessores, o Papa e o colégio dos bispos (CIC §869)". | — (CIC §869, já citado) |
| G1-04 | content/lessons/o-magisterio.md:49; fontes/introducao.md (o-magisterio #12) | "assentimento religioso" da inteligência → "assentimento religioso do seu espírito". | — (CIC §892, já citado) |
| G1-05 | content/glossary/cisma.md:10–12; fontes/glossario.md (cisma #2) | Acrescentei a referência `tipo: outra` "Santa Sé, Jubileu 2000, Il Giubileo viaggio nella Storia (1525–1550)". | JUB (já no registro, agora em `referencias`) |
| G1-06 | content/glossary/indulgencia.md:10–12; fontes/glossario.md (indulgencia #3) | Acrescentei a mesma referência `tipo: outra` do Jubileu. | JUB (já no registro, agora em `referencias`) |
| G1-07 | content/glossary/heresia.md:13; fontes/glossario.md (heresia, nota) | Retirei a frase sobre "grupos medievais que retomavam antigas heresias" e anotei a retirada no registro. | — |
| G1-08 | content/glossary/sacramento.md:11; fontes/glossario.md (sacramento #1) | A citação passou ao plural literal: "um dos "sinais eficazes da graça, instituídos por Cristo e confiados à Igreja" (CIC §1131)". | — (CIC §1131, já citado) |
| G1-09 | content/glossary/deposito-da-fe.md:8, 13; fontes/glossario.md (deposito-da-fe #2, #3) | Acrescentei "(CIC §86, §97)" ao fim da frase, e a citação passou a "CIC §84, §86, §97". Criei duas linhas novas no registro. | CIC §86, §97 (p1s1c2_50-141_po.html) |
| G1-10 | content/glossary/papa.md:8, 13; fontes/glossario.md (papa #4) | Acrescentei "(CIC §883)" a "cabeça do colégio dos bispos", e a citação passou a "CIC §882–883". Criei uma linha nova no registro. | CIC §883 (p1s2cap3_683-1065_po.html) |
| G1-11 | fontes/introducao.md (o-que-e-a-igreja #21) | Nova linha no registro: o Vaticano II é um concílio ecumênico (CD 20, "o sagrado Concílio Ecuménico declara"). A lição não mudou. | Christus Dominus 20 |
| G1-12 | content/quizzes/a-biblia.yaml:8–10; content/quizzes/escritura-e-tradicao.yaml:9; content/quizzes/estrutura-da-igreja.yaml:11–13; fontes/introducao.md (a-biblia #2, escritura-e-tradicao #2, estrutura-da-igreja #13) | `referencias` dos quizzes: acrescentei `concilio` Dei Verbum 11 (a-biblia) e Lumen Gentium 28 (estrutura-da-igreja), e a citação de escritura-e-tradicao passou de "Dei Verbum 9–10" a "Dei Verbum 7, 9–10". | DV 7, DV 11, LG 28 (reabertos) |

## Pendências e observações

- Nenhuma linha G1 exigiu mudar arquivos de outros grupos.
- R-g1-005 (`reforma.md`) foi descartado pelo avaliador e não mudou.
- `go test -count=1 ./backend/...`: passou. A primeira execução falhou em `contentruntime` enquanto outros grupos editavam ao mesmo tempo. A segunda passou sem mudanças minhas.
