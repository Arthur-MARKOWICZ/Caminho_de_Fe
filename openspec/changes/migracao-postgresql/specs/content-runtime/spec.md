# Spec Delta

## REMOVED Requirements

### Requirement: Progress recorded before XP existed is credited once
**Reason**: O learner store passa a ser um banco PostgreSQL novo, criado por uma migração inicial consolidada. Não existe store PostgreSQL anterior ao XP para atualizar, então o backfill na abertura do store deixa de ter função.
**Migration**: O progresso do SQLite local do autor é transferido pelo comando de importação da issue 01 (contas de aprendiz), que recalcula o XP pelas regras de `gamification` ao gravar na conta. Até lá, o arquivo SQLite antigo continua intacto no disco.
