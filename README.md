# tokens-monitor

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

- **Clic:** abre junto al icono una ventana con el cupo de 5 horas y el semanal de cada uno, su hora de reinicio y los tokens de hoy. Se cierra al hacer clic fuera. Barras azules hasta el 50 %, naranjas hasta el 80 % y rojas a partir de ahí.
- **Icono:** color del cupo más alto.
- **Clic derecho:** Actualizar datos, Iniciar con el sistema, Buscar actualización y Salir.

## Instalar

Descarga el fichero de tu sistema en [Releases](../../releases/latest), ábrelo y marca **Iniciar con el sistema** en su menú.

- **Windows:** como no está firmado, Windows avisa. Pulsa *Más información* > *Ejecutar de todas formas*.
- **Mac y Linux:** desde una terminal, en la carpeta de descarga:

  ```
  chmod +x tokens-monitor-*
  xattr -c tokens-monitor-*    # solo Mac
  ./tokens-monitor-* &
  ```

  En Linux el escritorio tiene que mostrar iconos de bandeja (en GNOME, con la extensión AppIndicator).

No hay que iniciar sesión ni configurar nada. El cupo es el de tu cuenta, y el programa lo lee de los ficheros que Claude Code y Codex guardan en el equipo al usarlos, desde la terminal o desde cualquier editor. Basta con tenerlos instalados y usarlos con tu suscripción.

## Qué lee

- `~/.claude/projects` y `~/.codex/sessions`: tokens, y cupo de Codex.
- `~/.claude.json`: cupo de Claude. Solo existe con suscripción y se actualiza cuando Claude Code lo consulta.

No lee credenciales. Solo se conecta a la red al pulsar **Buscar actualización**: consulta la última release de este repositorio y, si hay una nueva, descarga el ejecutable, comprueba su SHA-256 y se reinicia con él.

## Compilar

Necesita Go y un compilador de C ([requisitos de Fyne](https://docs.fyne.io/started/)).

```
go build .
```

En Windows, `go build -ldflags -H=windowsgui .` para que no abra una consola.
