# ♟ Salão de Xadrez — versão Go

Xadrez completo com IA de 10 níveis. O motor, o servidor e a interface
estão todos dentro do programa Go — compila para um único executável.

## Como rodar

Requisito: Go 1.21+ (https://go.dev/dl/)

    go build -o xadrez .
    ./xadrez

Depois abra http://localhost:8080 no navegador e jogue.

Opções:
    ./xadrez -porta 3000     # usa outra porta
    ./xadrez -perft          # roda os testes de correção do motor

## Arquivos

- engine.go — motor: regras, geração de lances, avaliação, busca alfa-beta
- main.go   — servidor HTTP e controle da partida
- ui.go     — interface gráfica (HTML embutido no binário)

## Níveis

1 Curioso (~400) ... 10 Grão-Mestre (2200+, calcula 6 lances à frente).
