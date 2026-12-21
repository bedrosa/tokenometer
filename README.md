# tokens-monitor

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

- **Icono:** color del cupo más alto. Azul hasta el 50 %, naranja hasta el 80 %, rojo a partir de ahí.
- **Clic izquierdo:** página con cuatro barras (Claude y Codex, 5 horas y semanal) y la hora de reinicio.
- **Clic derecho:** menú. **Ratón encima:** tokens de hoy.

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

No usa la red ni lee credenciales.

## Compilar

```
go build .
```

En Windows, `go build -ldflags -H=windowsgui .` para que no abra una consola.
