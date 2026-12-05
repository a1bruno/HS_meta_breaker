# 0001 — Ler o Power.log do Hearthstone em vez de captura de tela/OCR

- Status: Aceito
- Data: 2026-12-05

## Contexto

O app precisa saber, em tempo real, quais cartas o oponente joga, qual é a classe dele e o estado da partida (turno, mana, campo). A primeira ideia era capturar a tela (via OBS) e reconhecer as cartas com OCR ou visão computacional.

O Hearthstone grava um log detalhado da partida, o `Power.log`, quando o log está ativado em `%LocalAppData%\Blizzard\Hearthstone\log.config`. Os deck trackers existentes (Hearthstone Deck Tracker, Firestone) usam esse arquivo. O log registra:

- criação de entidades, com o `CardID`;
- mudanças de zona (deck → mão → jogo → cemitério);
- mudanças de tags (mana, ataque, vida, turno).

## Decisão

Ler o `Power.log` continuamente (acompanhando o fim do arquivo) e interpretá-lo num estado da partida em memória. Não usar captura de tela nem OCR.

## Alternativas consideradas

- **OCR ou visão computacional sobre a tela ou o feed do OBS.** Descartada. É sujeita a erros (animações, sobreposições, resolução, idioma), mais pesada para rodar, e as ferramentas maduras são centradas em Python, o que conflita com a stack preferida.
- **OBS como fonte de captura.** Descartada junto com o OCR; deixou de ser necessária.

## Consequências

- A identificação das cartas é exata: o log entrega o `CardID`, sem etapa de reconhecimento.
- Interpretar texto e manter estado combina bem com Go (ver [0002](0002-go-single-binary-docker-only-on-server.md)).
- O usuário precisa ativar o `log.config` uma vez. O app deve detectar quando ele estiver ausente e explicar como ativar.
- O log só expõe informação pública. As cartas na mão do oponente não têm `CardID` até serem jogadas. Inferi-las é o papel da identificação de deck ([0003](0003-meta-snapshot-and-probabilistic-deck-ranking.md)).
- O app depende do formato do log, que a Blizzard pode mudar entre patches. O parser deve ficar isolado e coberto por testes com amostras reais de log.
- Primeira fatia: ler o `Power.log` e mostrar no terminal as cartas jogadas pelo oponente.
