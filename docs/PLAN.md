---
STATUS: ejecutado en local, espera publicación en cascada (master PUBLIC_PRESENCE F4)
---

# Recetas de movimiento para sitios públicos: `AppearOnScroll`, `ParallaxOnScroll`, `StickyGlass`

Decisión del dueño: `webtyp/docs/PUBLIC_PRESENCE_MASTER_PLAN.md` D5 (P7, opción C).

## Problema

La demo de `publicsite` se ve como una plantilla: las secciones aparecen de golpe, la foto del hero
está quieta y el encabezado se pierde al bajar. `layout/landing` no puede pedir nada de eso porque
`widgetstyle` no tiene receta (skill **widget-styling**: una receta faltante es un defecto aquí).

## Revisión de diseño (**api-design**)

1. **Antecedentes.** CSS «scroll-driven animations» (`animation-timeline: view()` / `scroll()`), ya usado en
   este repo por `Scroll()` (`scrollCueDecls`, `emit_flowdecls.go`). Encabezado fijo translúcido: patrón
   de Apple, Stripe, Linear (`position: sticky` + `backdrop-filter`), igual que `Veil()` usa `--veil-blur`.
2. **Prueba del nombre para novatos.** `AppearOnScroll()` = «aparece al hacer scroll»;
   `ParallaxOnScroll()` = «se mueve más lento al hacer scroll»; `StickyGlass()` = «queda pegado arriba,
   como vidrio». Sin parámetros: una sola forma de hacer cada cosa.
3. **Complejidad.** +3 `Option`, +3 campos de `rule`, +2 `@keyframes` emitidos solo si se usan. Sin
   JavaScript, sin tokens nuevos (`--space-6`, `--color-background`, `--veil-blur`, `--z-sticky`).
4. **Dónde vive.** `widgetstyle` (única fuente de movimiento, regla DRY de transiciones). Acoplamiento: cero
   — `landing`, `herobanner`, `contentcard` solo llaman la receta. Cero deuda: sin respaldo JS; donde el
   navegador no soporta `animation-timeline`, la animación dura 0 s con `fill: both` y el contenido queda
   en su estado final (visible, quieto), el mismo truco que `scrollCueDecls`.
5. **Qué borra.** Nada que exista; evita que cada tema escriba su propio CSS de entrada/parallax.

## Comportamiento

- `AppearOnScroll()`: `opacity` 0→1 y `translate` (propiedad individual, no `transform`, para no
  pisar `Lift()`/`Zoom()` del hover) de `--space-6` a `none`, rango `entry 0% cover 25%`.
- `ParallaxOnScroll()`: `translate` 0→20% en rango `exit`. El padre recorta (`overflow: hidden`), lo que
  lo vuelve el contenedor de scroll más cercano de la capa; por eso la receta publica en el padre
  (`:has(> capa)`) una línea de tiempo con nombre (`view-timeline: --tw-parallax`) medida contra el scroll
  real de la página, y la capa usa esa (`animation-timeline: --tw-parallax`).
- `StickyGlass()`: `position: sticky; top: 0; z-index: var(--z-sticky)`, fondo `--color-background` al 80 %
  con `color-mix`, `backdrop-filter: blur(var(--veil-blur))`. `Validate()` rechaza combinarlo con `As()`
  (dos fondos) y con `Backdrop()` (dos posiciones).
- Las tres se apagan con `@media (prefers-reduced-motion: reduce)` (`animation: none` en las dos de scroll).

## Pruebas (`tests` en el repo, conformidad)

`scrolldriven_test.go`: cada receta emite su `animation-timeline`, sus `@keyframes` una sola vez, se
silencia en `prefers-reduced-motion`; `StickyGlass` + `As()` y + `Backdrop()` son rechazados.

## Entrega

`gotest` ✅ en `widgetstyle`; luego `sitenav`, `landing`, `herobanner`, `contentcard` y `publicsite` las usan.
