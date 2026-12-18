# ara1948 · Corn and Maize Traditions

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**De la pamonha a la polenta: platos de maíz atados en un manojo de hojas.**

## Qué hace

Escala ocho tradiciones de maíz (pamonha, curau, polenta, angu, cuscuz de milho, bolo de milho, milho cozido y pipoca) por porciones, estimando mazorcas, hojas necesarias, gramos de ingredientes y dulzor por nivel de azúcar 0-3.

## Demo (determinística, sin conexión)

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

Gráfico generado por la propia herramienta (`./bin/ara1948 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1948 serve        # http://127.0.0.1:19480
./bin/ara1948 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1948","porta":19480}` — revisión de salud |
| `GET /api/demo` | resultado demo determinístico |
| `POST /api/bundle` | cálculo principal, cuerpo JSON como `exemplo/bundle.json` |

## Pruebas

```bash
make check
```

Las pruebas cubren cálculos del núcleo, validación, determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES, selector, localStorage) y los tres README.

## Privacidad

Todo corre localmente en 127.0.0.1 con cero dependencias: sin llamadas de red, sin telemetría, sin cuenta. Tus entradas nunca salen de tu máquina.

## Límites honestos

Un cuaderno de tradiciones con proporciones aproximadas; variedades y molienda cambian mucho la absorción de agua. Ajusta el líquido poco a poco y sigue la seguridad alimentaria local para maíz fresco.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (19xx · Comida, Sabor y Orígenes).
