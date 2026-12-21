# tokens-monitor

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

- **Ratón encima:**

  ```
  ███░░░░░ Claude 5h 34% 14:10
  ██████░░ Claude 7d 81% mar 17:00
  ██░░░░░░ Codex 5h 23% 14:07
  ██░░░░░░ Codex 7d 19% dom 23:32
  ```

- **Icono:** color del cupo más alto. Azul hasta el 50 %, naranja hasta el 80 %, rojo a partir de ahí.
- **Clic:** menú con los tokens de hoy.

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
