## ADDED Requirements

### Requirement: Reports have a triage state
Todo reporte SHALL ter um estado (`open`, `resolved` ou `dismissed`) e uma nota opcional. Um reporte novo SHALL nascer `open`, e os reportes já gravados SHALL ser migrados para `open`.

#### Scenario: New report is open
- **WHEN** um leitor envia um reporte válido
- **THEN** o reporte é gravado com estado `open` e sem nota

## REMOVED Requirements

### Requirement: Author reads reports through the command line
**Reason**: a leitura e a triagem passam para a área administrativa (capacidade `admin-reports`), e manter dois caminhos de leitura duplicaria a regra de acesso.
**Migration**: usar `GET /api/v1/admin/reports` ou a tela "Reportes" no painel.
