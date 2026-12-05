# 0003 — Snapshot diário do meta em armazenamento local; ranking probabilístico dos decks do oponente

- Status: Aceito (implementação adiada para depois da primeira fatia)
- Data: 2026-12-05

## Contexto

Para reduzir o que o oponente pode jogar, o app compara as cartas reveladas com as listas de deck conhecidas do meta. A primeira ideia era chamar a API de um site de metagame a cada carta jogada pelo oponente.

Durante a partida, isso colocaria chamadas de rede no caminho crítico. Uma resposta lenta, um limite de requisições ou uma mudança de formato deixariam o app cego no meio do turno. Além disso, o meta muda em dias, não em segundos.

Os oponentes raramente jogam a lista publicada exata. Aparecem *tech cards* que não estão em nenhuma lista do meta.

## Decisão

1. **Sincronizar antes, jogar offline.**
   - Um serviço de sincronização no servidor (Docker, ver [0002](0002-go-single-binary-docker-only-on-server.md)) busca os dados do meta uma vez por dia e publica um snapshot (listas de deck, cartas, taxa de uso).
   - O cliente baixa o snapshot na primeira execução do dia e grava localmente. Durante a partida, ele só lê o armazenamento local.
   - Se a sincronização falhar, o cliente continua usando o último snapshot.
2. **Modelar carta–deck como relação bipartida, armazenada em tabela.**
   - Conceitualmente, é um grafo bipartido: nós de carta, nós de deck e a aresta "o deck contém a carta (com N cópias)".
   - As consultas têm um salto só (carta → decks). Basta uma tabela muitos-para-muitos (`deck_cards(deck_id, card_id, copies)`) ou um índice invertido em memória (`map[cardID][]deckID`). Não é preciso banco de grafos.
3. **Ranquear, não filtrar.**
   - Filtrar primeiro pela classe, conhecida pelo herói do oponente no início da partida.
   - Dar uma nota a cada deck candidato. A crença inicial vem da taxa de uso e é atualizada pelas cartas reveladas, por exemplo `taxa_de_uso × (cartas reveladas no deck / cartas reveladas)`.
   - Uma carta fora de todas as listas reduz as notas, mas nunca esvazia o resultado.

## Alternativas consideradas

- **Consultar uma API de meta a cada carta revelada.** Descartada: latência e disponibilidade no caminho crítico, limites de requisição, uma chamada por usuário por carta.
- **Banco de grafos (ex.: Neo4j).** Descartada. Ele se destaca em percursos de vários saltos; aqui é um salto só, sobre um volume pequeno (centenas de decks, poucos milhares de cartas).
- **Filtro rígido (`HAVING COUNT = cartas reveladas`).** Descartada: uma única *tech card* resulta em zero candidatos.

## Consequências

- As partidas funcionam offline e com latência previsível.
- Mudanças de formato da fonte são corrigidas uma vez, no servidor.
- O motor do armazenamento local ainda está em aberto. O volume é pequeno, então a expectativa é um armazenamento embarcado.
- Verificar os termos de uso da fonte do meta antes de coletar dados dela. Os dados das cartas podem vir do HearthstoneJSON, que usa os mesmos `CardID` do log.
- Em aberto: o motor de sugestão de jogada (minha melhor jogada dado o que o oponente pode fazer) ainda não foi decidido.
