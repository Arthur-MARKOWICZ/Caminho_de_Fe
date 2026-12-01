# Tasks

## 1. Armazenamento e contrato

- [x] 1.1 Criar a migração `00006_content_reports.sql` com a tabela `content_report` (CHECKs de `kind`, `problem`, tamanhos; `learner_id` com `ON DELETE SET NULL`). Verificar: `go test ./internal/db/...` aplica a migração para cima e para baixo.
- [x] 1.2 Adicionar queries sqlc `InsertContentReport` e `ListContentReports` e regenerar. Verificar: `sqlc generate` sem diff pendente e código compilando.
- [x] 1.3 Declarar `POST /api/v1/reports` no OpenAPI (corpo, 201, 400, 404, 413, 429) e regenerar `types.gen.go` e `web/src/api/schema.d.ts`. Verificar: build do backend e `tsc` do web passam.

## 2. Backend

- [x] 2.1 Adicionar ao Content Runtime o método de criar reporte, que valida o alvo (`lesson`, `library`, `glossary`, `timeline`, `quiz`), o tipo, o texto e o e-mail e grava com o aprendiz opcional. Verificar: testes cobrindo alvo inexistente, tipo inválido, texto vazio e longo, e-mail inválido e gravação válida.
- [x] 2.2 Adicionar `Limits.ReportIP` (5/hora) e o handler `POST /reports` com `limitByIP` e `decodeJSON` de 8 KiB; montar a rota no router. Verificar: teste `httptest` de 201 anônimo, 201 com sessão guardando a conta, 400, 404, 413 e 429, e de que a resposta não traz o e-mail.
- [x] 2.3 Adicionar o subcomando `reports list|export` em `cmd/server` e registrá-lo no `usage`. Verificar: teste do comando com reportes gravados e com banco vazio.

## 3. Web

- [x] 3.1 Criar o componente `ReportProblem` (botão discreto + `<dialog>` com tipo, texto, e-mail opcional, aviso de privacidade, estados de envio, sucesso e erro mantendo o texto). Verificar: teste de componente para envio com sucesso, falha e foco/teclado.
- [x] 3.2 Usar o componente nas páginas de lição, verbete, termo do glossário, evento e no resultado do quiz. Verificar: testes de página confirmam o botão e o `kind`/`id` enviados em cada uma.

## 4. Privacidade e fechamento

- [x] 4.1 Documentar no `README.md` a finalidade, o e-mail opcional, a retenção proposta de 12 meses e a limpeza manual dos reportes, e como usar `server reports`. Verificar: leitura do README e comando de exemplo funcionando.
- [x] 4.2 Rodar a suíte completa (`go test ./...`, testes e build do web) e `openspec validate reportar-erro-conteudo`. Verificar: tudo verde.
