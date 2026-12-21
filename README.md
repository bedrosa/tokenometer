# tokens-monitor

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

![Ventana del monitor junto a su icono en la bandeja de Windows](docs/ventana.png)

- **Clic:** abre junto al icono una ventana con el cupo de 5 horas y el semanal de cada uno, su hora de reinicio y los tokens de hoy y de la semana del cupo (desde su último reinicio), con lo que costarían en euros si se pagaran por API. Los tokens son los de este equipo; el porcentaje del cupo es el de toda la cuenta. Solo muestra los que estén instalados: si usas solo Claude Code o solo Codex, sale solo ese. Lee los datos al abrirse y se cierra al hacer clic fuera; mientras no la abres, no lee nada. Barras azules hasta el 50 %, naranjas hasta el 80 % y rojas a partir de ahí.
- **Ver detalle**, al pie de la ventana: tokens y coste por modelo (hoy, 7 o 30 días), separados en entrada, escritura y lectura de caché y salida, y un calendario con un círculo por día, mayor cuanto más se gastó (en coste o en tokens). Al pulsar un día sale su desglose.
- **Clic derecho:** Iniciar con el sistema, Idioma (español o inglés), Tamaño (de la letra y las ventanas), Buscar actualización y Salir.

![Ventana de detalle con el calendario](docs/detalle.png)

## Instalar

Descarga el fichero de tu sistema en [Releases](../../releases/latest), ábrelo y marca **Iniciar con el sistema** en su menú.

| Sistema | Fichero |
|---|---|
| Windows | `tokens-monitor-windows.exe` |
| Mac (chip M o Intel) | `tokens-monitor-macos.zip` |
| Linux | `tokens-monitor-linux` |

- **Windows:** como no está firmado, Windows avisa. Pulsa *Más información* > *Ejecutar de todas formas*.
- **Mac:** descomprime el zip y abre `tokens-monitor.app` (puedes moverla a Aplicaciones). La primera vez macOS la bloquea porque no está firmada por Apple: ve a *Ajustes del Sistema* > *Privacidad y seguridad* y pulsa *Abrir igualmente*. Después se abre con doble clic.
- **Linux:** desde una terminal, en la carpeta de descarga:

  ```
  chmod +x tokens-monitor-linux
  ./tokens-monitor-linux &
  ```

  En Linux el escritorio tiene que mostrar iconos de bandeja (en GNOME, con la extensión AppIndicator).

No hay que iniciar sesión ni configurar nada. El cupo es el de tu cuenta, y el programa lo lee de los ficheros que Claude Code y Codex guardan en el equipo al usarlos, desde la terminal o desde cualquier editor. Basta con tener instalado uno de los dos, o los dos, y usarlo con tu suscripción.

## Qué lee

- `~/.claude/projects` y `~/.codex/sessions`: tokens, y cupo de Codex.
- `~/.claude.json`: cupo de Claude. Solo existe con suscripción y se actualiza cuando Claude Code lo consulta.

Guarda en su carpeta de datos un `historial.json` con los totales por día y modelo (solo números), para que el calendario no pierda días cuando Claude Code borra sus registros antiguos (por defecto, a los 30 días).

El coste es una estimación con los precios públicos de la API de cada modelo (en [precios.json](precios.json)) y el cambio dólar-euro de referencia del Banco Central Europeo. Los modelos sin precio público, como `codex-auto-review`, no se cuentan: en el detalle salen con un guion en el coste.

Los precios se actualizan solos: cada lunes una [action](.github/workflows/precios.yml) lee las tablas oficiales de Anthropic y OpenAI y, si hay modelos nuevos o precios distintos, publica una versión nueva. Antes comprueba que ningún modelo desaparece, que todos tienen precio y que ninguno cambia más de un 50 %; si algo no cuadra, no publica nada y abre un issue.

No lee credenciales. Se conecta a la red solo para dos cosas: descargar una vez al día el [cambio del BCE](https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml) (sin conexión usa el último guardado, y si nunca lo ha tenido muestra el coste en dólares), y al pulsar **Buscar actualización**, que consulta la última release de este repositorio y, si hay una nueva, descarga el ejecutable, comprueba su SHA-256 y se reinicia con él.

## Compilar

Necesita Go y un compilador de C ([requisitos de Fyne](https://docs.fyne.io/started/)).

```
go build .
```

En Windows, `go build -ldflags -H=windowsgui .` para que no abra una consola.
