## 1. Agregados no backend

- [x] 1.1 Criar `backend/internal/db/queries/metrics.sql` (ativos por dia, conclusões por lição, aprendizes por lição, erro por questão) e gerar o sqlc
- [x] 1.2 Implementar a função pura de mascaramento (`<5`) e o mapeamento lição→trilha via `LessonPaths()`, com testes de unidade
- [x] 1.3 Testes de integração dos agregados contra o PostgreSQL de teste (janela, dedup no mesmo dia, lição órfã, ordenação por erro)

## 2. CLI

- [x] 2.1 Criar `backend/cmd/server/metrics.go` com `active`, `completion` e `quiz`, flags `--days`, `--limit`, `--json` e `dbFlags`
- [x] 2.2 Registrar `metrics` em `main.go` (despacho e texto de uso) e testar uso inválido (código 2) e banco vazio
- [x] 2.3 Teste que garante saída sem campos de conta e com contagens pequenas mascaradas
- [x] 2.4 Documentar o CLI no README

## 3. Política de privacidade

- [x] 3.1 Confirmar que `accessLog`, o limiter e o Caddyfile não persistem IP, e registrar a condição em `docs/deploy.md`
- [x] 3.2 Criar `PrivacyPage` com os dados guardados, finalidades, retenção de 12 meses (reportes e auditoria), ausência de cookies de terceiros e o que as métricas cobrem e não cobrem
- [x] 3.3 Adicionar a rota `privacidade`, o link no rodapé e o título/metadados da página
- [x] 3.4 Incluir `/privacidade` no `sitemap.xml` (`seo.go`) e atualizar o teste de SEO
- [x] 3.5 Teste web: página acessível sem login e link presente no rodapé
- [x] 3.6 Ajustar README e specs que citam a política como "gancho" para apontarem para `/privacidade`

## 4. Verificação

- [x] 4.1 `go test ./...`, `go vet`, `tsc -b`, vitest e `openspec validate metricas-de-uso-agregadas --strict`
