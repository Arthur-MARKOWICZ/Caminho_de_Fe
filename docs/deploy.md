# Deploy — Caminhos da Fé

Host público: **https://caminho-de-fe.arthurmlopes.systems**  
VPS: Hostinger KVM 2 (`103.199.187.185`), compartilhada com outros sites sob `*.arthurmlopes.systems`.

Este documento cobre bootstrap manual, o workflow `.github/workflows/deploy.yml`, nomes de secrets/vars do GitHub (sem valores), DNS, segredos na VPS, rollback, logs, dados e smoke.

## Arquitetura resumida

| Camada | Papel |
|--------|--------|
| DNS A `caminho-de-fe` → `103.199.187.185` | Aponta o subdomain para a VPS |
| Nginx no host (esta VPS) | TLS (Let's Encrypt/certbot), HSTS, gzip; site em `deploy/nginx/caminho-de-fe.conf` |
| App (Docker) | Escuta só em `127.0.0.1:8088` → container `:8080` |
| Postgres (Docker) | Rede interna do Compose; **sem** publish público |
| Imagem | `ghcr.io/arthur-markowicz/caminho_de_fe` (tags `:latest` e SHA) |

Arquivos no repo: `compose.prod.yaml`, `deploy/nginx/caminho-de-fe.conf`, `deploy/Caddyfile.caminho-de-fe` (referência se migrar para Caddy), `.github/workflows/deploy.yml`.

**Nota:** a VPS Hostinger deste projeto já usa **nginx** + certbot (como gastos/rotina/horas), não Caddy. O snippet Caddy permanece só como alternativa documentada.

## DNS

- Zona: `arthurmlopes.systems`
- Registro: **A** `caminho-de-fe` → `103.199.187.185` (TTL alinhado aos outros subdomains)
- Sem AAAA no MVP
- Confirmar com `dig +short caminho-de-fe.arthurmlopes.systems A` antes do primeiro smoke HTTPS

## Bootstrap manual (uma vez na VPS)

1. **Diretório de deploy** (exemplo): `/opt/caminhos-da-fe/` com `compose.prod.yaml` (cópia do repo) e, se útil, um clone ou só os artefatos necessários.
2. **Segredos na VPS** — arquivo restrito, por exemplo `/etc/caminhos-da-fe/env` (`chmod 600`, dono root ou usuário de deploy):
   - `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` (user e banco dedicados ao projeto)
   - `DATABASE_URL` apontando para o serviço `postgres` da rede Compose (ex.: `postgres://caminhos:<senha>@postgres:5432/caminhos?sslmode=disable`)
   - `APP_ORIGIN=https://caminho-de-fe.arthurmlopes.systems` (recomendado)
   - `PUBLIC_BASE_URL=https://caminho-de-fe.arthurmlopes.systems` (origem pública, sem caminho; usada em `canonical`, Open Graph e `/sitemap.xml`; o padrão do `compose.prod.yaml` já é este valor; sem ela o servidor sobe, mas omite essas URLs e `/sitemap.xml` responde 404)
   - `IMAGE=ghcr.io/arthur-markowicz/caminho_de_fe:<tag>` (opcional; padrão no compose é `:latest`)
   - **Não** defina `INSECURE_COOKIE` em produção
3. **Login GHCR** na VPS (usuário de deploy): `echo "$GHCR_TOKEN" | docker login ghcr.io -u <user> --password-stdin` (token só na máquina / secret do Actions, nunca no Git).
4. **Primeiro up**:
   ```bash
   cd /opt/caminhos-da-fe
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env pull
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env up -d
   ```
5. **Seed de conteúdo**: o deploy (GitHub Actions) roda `content seed --add-missing` a cada vez, entre o `pull` e o `up -d`: só entram os documentos do pacote que o banco ainda não tem (nada existente é alterado, republicado ou despublicado), e uma falha aborta o deploy antes de trocar os containers. Na primeira vez, num banco vazio, o mesmo comando faz o seed inicial:
   ```bash
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env run --rm app \
     content seed --add-missing --dir /app/content
   ```
   Se o import falhar, o deploy para antes de trocar os containers e o erro aparece no log do passo "Deploy on VPS over SSH". O comando valida todo o conteúdo publicado depois de adicionar os documentos novos, então um conteúdo que já está quebrado no banco (por exemplo um termo despublicado no admin que outros itens ainda relacionam) também o faz falhar: corrija no admin ou com `--replace` e rode o deploy de novo (`workflow_dispatch`).
   `--replace` só é necessário para **editar documentos que já existem** em produção (ele sobrescreve versões editadas no admin e despublica o que não está no pacote), e então manualmente:
   ```bash
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env run --rm app \
     content seed --replace --dir /app/content
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env kill -s HUP app
   ```
6. **Nginx**: instalar `deploy/nginx/caminho-de-fe.conf` em `sites-available`/`sites-enabled`, emitir certificado (`certbot certonly --nginx -d caminho-de-fe.arthurmlopes.systems`), `nginx -t` e reload — **sem** alterar os outros vhosts.
7. Smoke local e público: `curl -fsS http://127.0.0.1:8088/healthz` e `curl -fsS https://caminho-de-fe.arthurmlopes.systems/healthz`.

## GitHub Actions — workflow de deploy

Arquivo: `.github/workflows/deploy.yml` (separado do CI).

### Quando roda

- **`workflow_dispatch`**: deploy manual (Actions → Deploy → Run workflow), útil no primeiro publish e em rollback.
- **`workflow_run`**: após o workflow **CI** concluir com sucesso na branch **`main`** (sem auto-deploy em pull request).

### O que o job faz

1. Build da imagem a partir do `Dockerfile` na raiz.
2. Push para o GHCR (`IMAGE_NAME`, tags `latest` e SHA curto do commit).
3. SSH na VPS: `docker compose -f compose.prod.yaml pull && up -d` no diretório configurado.
4. Smoke: `curl -fsS https://caminho-de-fe.arthurmlopes.systems/healthz` — o job **falha** se unhealthy.

### Secrets (Settings → Secrets and variables → Actions)

Somente **nomes** (valores nunca vão para o Git):

| Nome | Uso |
|------|-----|
| `DEPLOY_SSH_KEY` | Chave privada SSH do usuário de deploy na VPS |
| `DEPLOY_HOST` | Host/IP da VPS (ex. o IP público) |
| `DEPLOY_USER` | Usuário SSH de deploy |
| `GHCR_TOKEN` | Token com `read:packages` para `docker login`/`pull` na VPS |

O `GITHUB_TOKEN` padrão do Actions basta para **push** no GHCR (permissão `packages: write` no job). O pull na VPS usa `GHCR_TOKEN` no passo SSH do `deploy.yml`.

### Variables (Settings → Variables)

| Nome | Uso sugerido |
|------|----------------|
| `DEPLOY_COMPOSE_PATH` | Diretório na VPS com `compose.prod.yaml` (ex. `/opt/caminhos-da-fe`) |
| `DEPLOY_ENV_FILE` | Caminho do env na VPS (ex. `/etc/caminhos-da-fe/env`) |
| `IMAGE_NAME` | Nome da imagem no GHCR (ex. `ghcr.io/arthur-markowicz/caminho_de_fe`) |

### Como disparar manualmente

1. No GitHub: **Actions** → workflow **Deploy** → **Run workflow**.
2. Escolha a branch (em geral `main`) e confirme.
3. Aguarde build → push → SSH → smoke `/healthz`.

## Rollback

1. Identifique a tag/imagem boa anterior (digest ou SHA no GHCR / histórico do workflow).
2. Na VPS, ajuste `IMAGE=ghcr.io/arthur-markowicz/caminho_de_fe:<tag-anterior>` no env (ou passe `IMAGE=...` no compose) e rode:
   ```bash
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env pull
   docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env up -d
   ```
3. Ou dispare de novo o **Deploy** com `workflow_dispatch` apontando para o commit/tag anterior (rebuild + push daquela revisão).
4. DNS e nginx permanecem; só a imagem do app muda. Dados do Postgres no volume `pgdata` não são apagados pelo rollback de imagem.

## Logs

```bash
docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env logs -f app
docker compose -f compose.prod.yaml --env-file /etc/caminhos-da-fe/env logs -f postgres
```

Logs de acesso HTTP na borda ficam no nginx do host (fora deste compose).

**Condição da política de privacidade (`/privacidade`).** A página afirma que não gravamos IP em registro de acesso nem no banco, e que o registro de erros do servidor web pode conter o IP em caso de falha, só para diagnóstico. Isso só é verdade enquanto: o `accessLog` da aplicação registrar apenas método, rota, status e duração; os limitadores por IP continuarem em memória; e o nginx mantiver `access_log off` (`deploy/nginx/caminho-de-fe.conf`; o `error_log` continua ligado e pode registrar IPs de clientes em falhas; no Caddy de referência, não habilitar `log`). Se ligar qualquer log de acesso com IP, atualize a página antes.

**Retenção de 12 meses (pendente).** A política promete remover reportes e registros de auditoria após 12 meses, mas ainda não existe rotina automática: o autor precisa rodar periodicamente a limpeza manual (`DELETE FROM content_report WHERE created_at < now() - interval '12 months'` e `DELETE FROM admin_audit WHERE created_at < now() - interval '12 months'`).

## Dados

- Volume Docker `pgdata` (definido em `compose.prod.yaml`): conteúdo editorial publicado, contas, sessões e progresso.
- Backup offsite **não** faz parte deste procedimento (issue 05).
- Seed/reseed: subcomando `content seed` no container `app` (ver bootstrap); documentos novos entram sozinhos a cada deploy (`--add-missing`).

## SEO e prévia de link

O servidor injeta título, descrição, `canonical` e `og:*` no `<head>` das lições, entradas da biblioteca, eventos e termos do glossário, e serve `/robots.txt` e `/sitemap.xml` (gerados do conteúdo publicado; recarregam com o `SIGHUP`). Depois de publicar:

1. Confira a prévia de uma lição e de `/glossario/<termo>` no WhatsApp ou no [Facebook Sharing Debugger](https://developers.facebook.com/tools/debug/) (a imagem padrão é `/og-default.png`).
2. `curl -s https://caminho-de-fe.arthurmlopes.systems/robots.txt` deve apontar para o sitemap.
3. Envie `https://caminho-de-fe.arthurmlopes.systems/sitemap.xml` no Google Search Console.

## Sessão / cookies

O cookie de sessão (`session`) já sai com **HttpOnly**, **Secure** e **SameSite=Lax** por padrão (`backend/internal/auth/http.go`).  
`Secure` só é desligado com `-insecure-cookie` ou `INSECURE_COOKIE=1` (desenvolvimento local). Em produção atrás do nginx HTTPS: **não** defina `INSECURE_COOKIE`; nenhuma alteração de código foi necessária para HTTPS.

`APP_ORIGIN=https://caminho-de-fe.arthurmlopes.systems` restringe Origins em mutações; o proxy em loopback já entra em `TrustedProxies` (loopback) para `X-Forwarded-For`.

## Smoke

### Automático (Actions)

Após cada deploy: `GET https://caminho-de-fe.arthurmlopes.systems/healthz` deve retornar 200 (processo + Postgres). O passo no `deploy.yml` usa `curl -fsS` e falha o job se a resposta não for OK.

### Manual (fluxo aprendiz — primeira publicação ou após mudança crítica)

1. Abrir `https://caminho-de-fe.arthurmlopes.systems`
2. **Cadastro** de uma conta de teste
3. **Login**
4. Abrir uma **lição**, concluir
5. Fazer o **quiz** associado
6. **Logout**
7. **Login** de novo e confirmar que o **progresso** (lição/quiz) permanece

Checklist rápido de saúde:

```bash
curl -fsS https://caminho-de-fe.arthurmlopes.systems/healthz
```
