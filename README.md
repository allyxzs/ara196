<p align="center">
  <img src="assets/demo.gif" width="820" alt="ARA 196 Impressão 3D Básica em ação">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Logo do ARA 196 Impressão 3D Básica">
</p>

# ARA 196 · Impressão 3D Básica

**Modelagem, fatiamento e primeiros objetos — camada por camada, sem mistério.**

O ARA 196 é a bancada de estreia de quem ganhou (ou sonha com) uma impressora 3D: você descreve o objeto, ele estima **camadas, massa, metros de filamento, tempo e custo**, sugere temperaturas por material (PLA, PETG, ABS, TPU), alerta para configurações que costumam dar errado e apresenta **seis primeiros objetos** em ordem de aprendizado. Roda só na sua máquina, em Go com biblioteca padrão.

![Interface do ARA 196](assets/print.png)

## O que ele faz

- **Estimador de fatiamento** — dimensões, parede, preenchimento, camada, velocidade e material viram camadas, gramas, metros, tempo e custo (material + energia).
- **Materiais explicados** — PLA, PETG, ABS e TPU com temperatura de bico/mesa e quando usar cada um.
- **Alertas de iniciante** — camada grossa demais, preenchimento desperdiçado, ABS sem ventilação, altura além do eixo Z.
- **Primeiros objetos** — do cubo de calibração à engrenagem, com o que cada um ensina e a dica que salva a impressão.
- **Impressora na tela** — a UI escura violeta empilha as camadas do objeto conforme você mexe nos controles.

## Demo (saída real, determinística)

```text
ARA 196 — Impressão 3D Básica (demo determinística, 2026-12-16)
Objeto: Suporte de celular em PLA (bico 200 °C, mesa 60 °C)
Camadas: 350 · massa 45.8 g · filamento 15.36 m · tempo ~2h51
Custo estimado: R$ 5.33 (material R$ 5.04 + energia R$ 0.29)
Alerta: Configuração tranquila para uma primeira impressão.
Primeiros objetos sugeridos:
  - Cubo de calibração 20×20×20 (primeiro dia, ~25 min): Conferir medidas reais com paquímetro e ajustar o fluxo.
  - Chaveiro com seu nome (primeiro dia, ~30 min): Texto em relevo, troca de cor por pausa e aderência da primeira camada.
  - Suporte de celular (primeira semana, ~95 min): Ângulos, paredes e resistência: peça funcional de verdade.
  - Vaso espiral (modo vaso) (primeira semana, ~70 min): Parede única contínua: o fatiador em modo espiral.
  - Organizador de cabos (primeira semana, ~55 min): Medir o mundo real e modelar para encaixar nele.
  - Engrenagem simples (segundo mês, ~80 min): Tolerâncias e encaixes móveis: a arte dos 0,2 mm.
```

![Gráfico do ARA 196](assets/grafico.svg)

## Como rodar

```bash
./bin/ara196 demo
./bin/ara196 estimar exemplo/pedido.json
./bin/ara196 serve
```

Depois abra `http://127.0.0.1:1960` — só nesta máquina.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara196","porta":1960}`
- `GET /api/demo` → estimativa demo + primeiros objetos + materiais
- `POST /api/estimar` → corpo JSON do pedido, resposta com a estimativa completa

> **Ressalva honesta:** é uma estimativa educacional com modelo simplificado (caixa envolvente × fator de forma 0,25) e preços de referência fictícios. O fatiador da sua impressora dá o número fino; vigie a primeira camada e siga as orientações de segurança do fabricante (bico quente, ventilação).

## Testes

```bash
make check   # testes + gráfico determinístico (diff) + demo + exemplo
```

## Privacidade

Local e privado: servidor só em `127.0.0.1:1960`, sem rede externa, sem CDN,
sem telemetria e zero dependências — só a biblioteca padrão. Nenhum dado sai
da sua máquina.

## Licença

MIT © 2026 allyxzs. Família ARA 1xx — Fundamentos & Aprendizado.
