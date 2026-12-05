# HS Meta Breaker

Assistente para Hearthstone que lê o log do jogo, identifica o deck do oponente a partir do meta atual e, futuramente, sugere a melhor jogada considerando o que o oponente pode fazer.

> Status: início do desenvolvimento. Primeiro marco: ler o `Power.log` e mostrar as cartas jogadas pelo oponente.

## Como funciona (planejado)

1. Lê o `Power.log` do Hearthstone em tempo real, sem captura de tela.
2. Ranqueia os decks mais prováveis do oponente a partir de um snapshot diário do meta, atualizado conforme as cartas são reveladas.
3. Sugere jogadas com base na sua mão, na sua mana e nas opções prováveis do oponente.

## Requisitos

- Hearthstone com o log ativado. Crie ou edite `%LocalAppData%\Blizzard\Hearthstone\log.config`:

  ```ini
  [Power]
  LogLevel=1
  FilePrinting=true
  ConsolePrinting=false
  Verbose=true
  ```

  Depois, reinicie o jogo.
- Go, para compilar a partir do código-fonte.

## Configuração

Copie `.env.example` para `.env` e ajuste os valores.

## Decisões de arquitetura

Ver [`docs/adr/`](docs/adr/):

- [0001 — Ler o Power.log em vez de OCR](docs/adr/0001-read-power-log-instead-of-ocr.md)
- [0002 — Cliente em Go como binário único; Docker só no servidor](docs/adr/0002-go-single-binary-docker-only-on-server.md)
- [0003 — Snapshot do meta e ranking probabilístico dos decks](docs/adr/0003-meta-snapshot-and-probabilistic-deck-ranking.md)
