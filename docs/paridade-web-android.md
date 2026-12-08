# Paridade entre web e Android

**Regra:** o app Android (`android/`) e a web (`web/`) têm as mesmas funcionalidades de aprendiz. A paridade **deve sempre ser mantida**, a menos que seja dito de forma clara e explícita que determinada mudança **não** deve ser espelhada.

## O que isso significa

- Funcionalidade nova ou alterada na web (rota, tela, fluxo, regra de negócio visível ao aprendiz) exige a mesma mudança no Android, e vice-versa. Os dois lados entram na mesma change do OpenSpec, ou a change registra qual issue/change cobre o outro lado.
- Sem instrução em contrário, o silêncio significa **manter a paridade**. Quem quiser quebrá-la precisa dizer, na issue, na change ou na conversa, algo como "só na web" ou "não precisa no Android". Essa decisão fica registrada no `proposal.md` da change.
- O contrato `openapi/openapi.yaml` é a fonte comum: o Android consome os mesmos endpoints. Só mudanças aditivas; o cliente tolera campos novos.

## Fora da paridade (decidido na issue 76)

- **Admin** continua só na web. Contas admin veem a experiência normal de aprendiz no app.
- **Privacidade** abre `/privacidade` no navegador, em vez de ter tela nativa.
- **Só na v1** (a revisitar): celular em retrato, sem layout de tablet/paisagem, sem deep links, sem offline.

Qualquer outra diferença deve ser tratada como lacuna de paridade, não como decisão.

## Como verificar

- Ao propor ou revisar uma change que toca o fluxo de aprendiz, confira se o outro cliente foi coberto ou se há exceção explícita registrada.
- O checklist rota-web → tela-Android (entregue na change 3 da issue 76) é o inventário de referência; atualize-o junto com qualquer rota nova.
