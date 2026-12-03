# Spec Delta

## ADDED Requirements

### Requirement: Header search leads to the search page
O cabeçalho SHALL ter um campo de busca com rótulo acessível, operável só pelo teclado, também no menu móvel. Ao enviar, SHALL levar a `/busca?q=<termo>`. A página `/busca` SHALL listar os resultados com tipo, título, trecho e link, e SHALL mostrar uma dica quando o termo for curto, um aviso quando nada casar, o total quando houver mais resultados do que os exibidos e o estado de falha padrão quando a API falhar.

#### Scenario: Submit from the header
- **WHEN** o leitor digita um termo no campo do cabeçalho e confirma com Enter
- **THEN** a SPA abre `/busca?q=<termo>` com os resultados

#### Scenario: No results
- **WHEN** nenhum conteúdo casa com o termo
- **THEN** a página informa que nada foi encontrado

#### Scenario: Short query
- **WHEN** o termo tem menos de 2 caracteres
- **THEN** a página mostra a dica de tamanho mínimo e não mostra erro

#### Scenario: Reload keeps the query
- **WHEN** o leitor recarrega `/busca?q=<termo>`
- **THEN** o campo e os resultados refletem o mesmo termo
