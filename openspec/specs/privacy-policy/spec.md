# privacy-policy Specification

## Purpose
Publicar a política de privacidade do site, com o que é guardado, por quanto tempo e o que as métricas de uso cobrem.

## Requirements

### Requirement: Public privacy policy page
O app web SHALL servir `/privacidade` sem exigir login, com a política de privacidade em português, linkada no rodapé de todas as páginas e listada no `sitemap.xml`.

#### Scenario: Reachable by anyone
- **WHEN** um visitante anônimo abre `/privacidade`
- **THEN** a página é exibida com título e metadados próprios

#### Scenario: Linked from the footer
- **WHEN** qualquer página é aberta
- **THEN** o rodapé contém um link para `/privacidade`

### Requirement: Policy states what is stored and for how long
A política SHALL descrever: os dados da conta e do progresso e a finalidade; os reportes de conteúdo (e-mail opcional, retenção de 12 meses); o registro de auditoria administrativa (retenção de 12 meses, sem e-mail nem dado de aprendizado); que o site não usa cookies de terceiros nem ferramentas externas de análise e não grava o endereço IP em registro de acesso nem no banco (o registro de erros do servidor web pode conter o IP em falhas); e que as métricas de uso são agregados anônimos de aprendizes com conta, sem lista de pessoas, e não cobrem visitantes sem conta.

#### Scenario: Retention is stated
- **WHEN** a política é lida
- **THEN** ela informa 12 meses para reportes e para a auditoria

#### Scenario: Metrics are described
- **WHEN** a política é lida
- **THEN** ela informa que há métricas agregadas só de contas e que visitantes sem conta não são medidos
