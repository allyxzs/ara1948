# ara1948 · Corn and Maize Traditions

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Da pamonha à polenta: pratos de milho amarrados num feixe de palha.**

## O que faz

Escala oito tradições de milho (pamonha, curau, polenta, angu, cuscuz de milho, bolo de milho, milho cozido e pipoca) por porções, estimando espigas, palhas necessárias, gramas de ingredientes e doçura por nível de açúcar 0-3.

## Demo (determinística, offline)

```bash
./bin/ara1948 demo
./bin/ara1948 bundle exemplo/bundle.json
```

```json
{
  "dish": "pamonha",
  "origin": "Goiás / festa junina",
  "servings": 12,
  "corn_kg": 2.16,
  "ears": 16,
  "husks": 24,
  "ingredients_g": {
    "butter": 96,
    "milk": 480,
    "queijo_coalho": 240,
    "salt": 12,
    "sugar": 300
  },
  "time_min": 90,
  "warnings": [
    "fresh_season",
    "wash_husks"
  ]
}
```

![Screenshot](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1948 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1948 serve        # http://127.0.0.1:19480
./bin/ara1948 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1948","porta":19480}` — checagem de saúde |
| `GET /api/demo` | resultado demo determinístico |
| `POST /api/bundle` | cálculo principal, corpo JSON como `exemplo/bundle.json` |

## Testes

```bash
make check
```

Os testes cobrem cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES, seletor, localStorage) e os três READMEs.

## Privacidade

Tudo roda localmente em 127.0.0.1 com zero dependências: sem chamadas de rede, sem telemetria, sem conta. Suas entradas nunca saem da sua máquina.

## Limites honestos

Um caderno de tradições com proporções aproximadas; variedades e moagem mudam muito a absorção de água. Ajuste o líquido aos poucos e siga a segurança alimentar local para milho fresco.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (19xx · Comida, Sabor & Origens).
