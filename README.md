# TokenSlop

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

- **No toca tus credenciales:** ni claves, ni cookies, ni sesión. Solo lee los registros que ya hay en el equipo.
- **No consume nada en reposo:** lee al abrir la ventana, no de fondo.
- **Casi sin red:** solo el cambio del euro y, cuando tú lo pides, buscar una versión nueva.
- **Windows, Mac y Linux**, en español o inglés.

![Ventana con las barras de cupo de Claude y Codex](docs/ventana.png)

- **Clic:** abre junto al icono una ventana con un panel por herramienta y dos barras en cada uno: el cupo de 5 horas y el semanal, con su porcentaje usado y su hora de reinicio. La raya clara de cada barra marca cuánto tiempo de la ventana ha pasado: si las celdas la superan, gastas más rápido que el reloj. Si al ritmo medio que llevas el cupo se va a acabar bastante antes del reinicio, sale cuándo ("agota 15:16"). Debajo, la actividad de los últimos 14 días y los tokens de hoy y de la semana del cupo (desde el día de su último reinicio, completo), con lo que costarían en euros si se pagaran por API. Los tokens son los de este equipo; el porcentaje del cupo es el de toda la cuenta. Solo muestra los que estén instalados: si usas solo Claude Code o solo Codex, sale solo ese. Junto a cada nombre sale de cuándo es su cupo; un ≈ indica que está calculado. Lee los datos al arrancar, al abrir la ventana y con su botón de actualizar; el resto del tiempo no lee nada. Se cierra al hacer clic fuera. Azul hasta el 50 %, ámbar hasta el 80 % y rojo a partir de ahí.
- **Ver detalle**, arriba en la ventana: tokens y coste por modelo (hoy, 7 o 30 días, 6 meses o un año), separados en entrada, escritura y lectura de caché y salida, el coste de cada día del último mes y un calendario con un círculo por día, mayor cuanto más se gastó. Al pasar el ratón por un día sale su desglose.
- **Clic derecho:** Iniciar con el sistema, Avisar al 90 % del cupo (apagado por defecto; activado, lee lo nuevo cada 5 minutos y manda una notificación), Idioma (español o inglés), Tamaño (de la letra y las ventanas), Buscar actualización y Salir.

Los símbolos de Claude y de OpenAI del fondo son marcas de sus dueños; este programa no tiene relación con ellos.

![Ventana de detalle con el calendario](docs/detalle.png)

## Instalar

Descarga el fichero de tu sistema en [Releases](../../releases/latest), ábrelo y marca **Iniciar con el sistema** en su menú.

| Sistema | Fichero |
|---|---|
| Windows | `tokenslop-windows.exe` |
| Mac (chip M o Intel) | `tokenslop-macos.zip` |
| Linux | `tokenslop-linux` |

- **Windows:** como no está firmado, Windows avisa. Pulsa *Más información* > *Ejecutar de todas formas*.
- **Mac:** descomprime el zip, mueve `TokenSlop.app` a Aplicaciones y ábrela desde ahí. La primera vez macOS la bloquea porque no está firmada por Apple: ve a *Ajustes del Sistema* > *Privacidad y seguridad* y pulsa *Abrir igualmente*. Después se abre con doble clic.
- **Linux:** desde una terminal, en la carpeta de descarga:

  ```
  chmod +x tokenslop-linux
  ./tokenslop-linux &
  ```

  Necesita glibc 2.38 o posterior (Ubuntu 24.04, Debian 13). El escritorio tiene que mostrar iconos de bandeja (en GNOME, con la extensión AppIndicator).

No hay que iniciar sesión ni configurar nada. El cupo es el de tu cuenta, y el programa lo lee de los ficheros que Claude Code y Codex guardan en el equipo al usarlos, desde la terminal o desde cualquier editor. Basta con tener instalado uno de los dos, o los dos, y usarlo con tu suscripción.

## Qué lee

- `~/.claude/projects`, `~/.codex/sessions` y `~/.codex/archived_sessions`: tokens, y cupo de Codex.
- `~/.claude.json`: cupo de Claude. Solo existe con suscripción.
- Si has cambiado esas carpetas con `CLAUDE_CONFIG_DIR` o `CODEX_HOME`, las que digan esas variables. En Mac y Linux, el programa solo las ve si están definidas para toda la sesión, no solo en la terminal.
- En Windows, también las mismas carpetas dentro de WSL, si está en marcha. No lo arranca.

Codex guarda su cupo con cada uso. Claude Code solo guarda el suyo cuando lo consulta (al escribir `/usage`), así que entre consultas se calcula con lo gastado en este equipo: en cada consulta el programa aprende cuánto gasto equivale a un punto del cupo. Es una estimación: no ve lo usado en otros equipos o en claude.ai hasta la siguiente consulta. En un equipo nuevo hace falta un primer `/usage` con algo de uso para el cupo de 5 horas, y dos en la misma semana para el semanal; hasta entonces, tras un reinicio sale "sin dato: abre /usage".

### Cupo exacto de Claude en la terminal

Si usas Claude Code en la terminal, puede pasarle a TokenSlop el cupo exacto con cada respuesta, sin `/usage` ni cálculos. Es opcional y el programa no cambia tu configuración: añade tú esto a `~/.claude/settings.json`, con la ruta del ejecutable y barras normales (`/`) también en Windows. Verás además el cupo en la barra de estado.

```json
"statusLine": { "type": "command", "command": "C:/ruta/tokenslop-windows.exe --statusline" }
```

En la extensión de VS Code no hay barra de estado, así que ahí se sigue calculando.

Guarda en su carpeta de datos un `historial.json` con los totales por día y modelo (solo números), para que el calendario no pierda días cuando Claude Code borra sus registros antiguos (por defecto, a los 30 días).

El coste es una estimación con los precios públicos de la API de cada modelo (en [precios.json](precios.json)) y el cambio dólar-euro de referencia del Banco Central Europeo. Los modelos que no están en las tablas de precios, como `codex-auto-review`, no se cuentan: en el detalle salen con un guion en el coste. Las compactaciones de Codex tampoco se incluyen.

Los precios se actualizan solos: cada lunes una [action](.github/workflows/precios.yml) lee las tablas oficiales de Anthropic y OpenAI y, si hay modelos nuevos o precios distintos, publica una versión nueva. Antes comprueba que ningún modelo desaparece, que todos tienen precio y que ninguno cambia más de un 50 %; si algo no cuadra, no publica nada y abre un issue.

No lee credenciales. Se conecta a la red solo para dos cosas: descargar una vez al día el [cambio del BCE](https://www.ecb.europa.eu/stats/eurofxref/eurofxref-daily.xml) (sin conexión usa el último guardado, y si nunca lo ha tenido muestra el coste en dólares), y al pulsar **Buscar actualización**, que consulta la última release de este repositorio y, si hay una nueva, descarga el ejecutable, comprueba su SHA-256 y se reinicia con él.

## Compilar

Necesita Go y un compilador de C ([requisitos de Fyne](https://docs.fyne.io/started/)).

```
go build .
```

En Windows, `go build -ldflags -H=windowsgui .` para que no abra una consola.
