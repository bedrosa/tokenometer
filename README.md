# tokens-monitor

Icono en la bandeja del sistema con el cupo de Claude Code y Codex.

Cuatro barras, de arriba abajo: Claude 5 horas, Claude semanal, Codex 5 horas, Codex semanal. Azul hasta el 50 %, naranja hasta el 80 %, rojo a partir de ahí. Al hacer clic se ven los porcentajes y la hora de reinicio; al pasar el ratón, los tokens de hoy.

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

No hay que iniciar sesión ni configurar nada: lee los ficheros que Claude Code y Codex ya guardan en tu equipo al usarlos, desde cualquier terminal o editor.

## Qué lee

- `~/.claude/projects` y `~/.codex/sessions`: tokens, y cupo de Codex.
- `~/.claude.json`: cupo de Claude. Solo existe con suscripción y se actualiza cuando Claude Code lo consulta.

No usa la red ni lee credenciales.

## Compilar

```
go build .
```

En Windows, `go build -ldflags -H=windowsgui .` para que no abra una consola.
