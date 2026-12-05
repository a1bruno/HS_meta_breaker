# 0002 — Cliente em Go como binário único; Docker só para serviços no servidor

- Status: Aceito
- Data: 2026-12-05

## Contexto

A preferência é por Go (C como segunda opção), evitando Python. O Docker foi cogitado para que o programa rode em outros computadores.

O cliente roda junto com o jogo, que só existe para Windows e macOS. Ele lê um arquivo no disco da máquina (`Power.log`, ver [0001](0001-read-power-log-instead-of-ocr.md)).

## Decisão

- Escrever o cliente em Go e distribuí-lo como um binário estático único, compilado para cada sistema (`GOOS=windows`, `GOOS=darwin`).
- Não colocar o cliente em container.
- Usar Docker para os serviços no servidor, começando pelo serviço de sincronização do meta ([0003](0003-meta-snapshot-and-probabilistic-deck-ranking.md)).

## Alternativas consideradas

- **C.** Descartada. Mesma portabilidade, mas o gerenciamento manual de memória e a biblioteca padrão mais fraca para arquivos, HTTP e JSON atrasam o desenvolvimento sem nenhum ganho aqui.
- **Python.** Descartada. Preferência pessoal, e a principal vantagem dele (ferramentas de OCR) deixou de existir com o 0001.
- **Cliente dentro do Docker.** Descartada. No Windows, exige Docker Desktop + WSL2 para cada usuário e a montagem da pasta de logs do jogo dentro do container. Além disso, notificações de mudança de arquivo não atravessam de forma confiável montagens do Windows. Um binário Go já entrega a portabilidade que o Docker daria.

## Consequências

- O usuário baixa um executável; não há runtime para instalar.
- Cada release precisa de um artefato por sistema operacional.
- O Docker continua no projeto onde resolve um problema real: deploy reproduzível do serviço de sincronização e, opcionalmente, CI.
