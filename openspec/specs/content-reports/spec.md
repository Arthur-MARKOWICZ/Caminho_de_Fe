# content-reports Specification

## Purpose
Permite que qualquer leitor aponte um possível erro doutrinário, histórico ou de digitação num conteúdo publicado, e que o autor receba esses reportes para revisão sem precisar de uma área administrativa online.

## Requirements

### Requirement: Reader can report a problem in a content item
O sistema SHALL aceitar um reporte sobre uma lição, um verbete da biblioteca, um termo do glossário, um evento da linha do tempo ou um quiz do pacote carregado. O reporte SHALL conter o tipo do conteúdo, o identificador, o tipo do problema (`doctrinal`, `historical`, `typo` ou `other`) e um texto livre não vazio.

#### Scenario: Report on a lesson
- **WHEN** o leitor envia um reporte do tipo `typo` com texto sobre uma lição existente
- **THEN** o sistema confirma a gravação com sucesso
- **AND** o autor consegue ver o reporte na listagem

#### Scenario: Unknown target
- **WHEN** o leitor envia um reporte para um identificador que não existe no tipo informado
- **THEN** o sistema recusa o reporte como alvo inexistente
- **AND** nada é gravado

#### Scenario: Invalid problem type or empty text
- **WHEN** o reporte traz tipo de problema fora da lista ou texto vazio
- **THEN** o sistema recusa o reporte como inválido

### Requirement: Reports are accepted without an account
O sistema SHALL aceitar reportes de visitantes sem sessão. Quando houver sessão, o reporte SHALL guardar a conta do leitor; sem sessão, SHALL guardar nenhuma conta. Apagar a conta SHALL manter o reporte e desassociá-lo da conta.

#### Scenario: Anonymous report
- **WHEN** um visitante sem sessão envia um reporte válido
- **THEN** o reporte é gravado sem conta associada

#### Scenario: Report from a signed-in learner
- **WHEN** um aprendiz com sessão envia um reporte válido
- **THEN** o reporte é gravado associado à conta dele

### Requirement: Report submissions are bounded
O sistema SHALL limitar o tamanho do corpo da requisição, do texto (2000 caracteres) e do e-mail, e SHALL limitar por IP a taxa de envio de reportes, respondendo "muitas requisições" ao exceder.

#### Scenario: Text too long
- **WHEN** o texto do reporte passa de 2000 caracteres
- **THEN** o sistema recusa o reporte como inválido

#### Scenario: Rate limit exceeded
- **GIVEN** um IP que já esgotou o limite de reportes da janela
- **WHEN** o mesmo IP envia outro reporte
- **THEN** o sistema recusa com status 429 e nada é gravado

### Requirement: Return e-mail is optional and private
O reporte MAY incluir um e-mail de retorno, que SHALL ser validado, normalizado e usado só para o autor responder. O e-mail SHALL NOT aparecer em nenhuma resposta pública da API nem no registro de acesso.

#### Scenario: Report with e-mail
- **WHEN** o leitor envia um reporte válido com e-mail
- **THEN** o e-mail é guardado com o reporte
- **AND** nenhuma resposta da API o devolve

#### Scenario: Malformed e-mail
- **WHEN** o e-mail informado não tem formato válido
- **THEN** o sistema recusa o reporte como inválido

### Requirement: Author reads reports through the command line
O sistema SHALL oferecer um comando do servidor que lista os reportes, do mais recente para o mais antigo, e um que os exporta em formato estruturado, ambos lendo direto do banco sem passar pela API HTTP.

#### Scenario: List reports
- **GIVEN** reportes gravados
- **WHEN** o autor executa o comando de listagem
- **THEN** cada reporte aparece com data, alvo, tipo do problema, texto, e-mail (se houver) e conta (se houver)

#### Scenario: No reports
- **WHEN** o autor executa a listagem sem reportes gravados
- **THEN** o comando informa que não há reportes e termina com sucesso

### Requirement: Report entry points in the web app
O app web SHALL oferecer a ação "Reportar um problema" nas páginas de lição, verbete, glossário, evento e no resultado do quiz, abrindo um formulário com tipo do problema, texto, e-mail opcional e aviso de privacidade. O formulário SHALL ser acessível por teclado e informar sucesso ou falha ao enviar.

#### Scenario: Successful submission
- **WHEN** o leitor preenche e envia o formulário numa lição
- **THEN** o app confirma o envio e fecha o formulário

#### Scenario: Submission fails
- **WHEN** o envio falha por rede ou limite de taxa
- **THEN** o app mostra uma mensagem de erro e mantém o texto digitado
