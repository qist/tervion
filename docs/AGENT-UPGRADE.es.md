<!-- source: AGENT-UPGRADE.md | locale: es | updated: 2026-12-14 -->
# Guía de actualización TERVION Agent

> Idiomas: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · Español · [Português](AGENT-UPGRADE.pt.md) · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Esta guía es para operadores que actualizan el Agent a través del panel. Se centra en plataformas distintas a linux/amd64 y linux/arm64, y en construir el Agent usted mismo. Los lanzamientos oficiales solo incluyen los archivos binarios linux/amd64 y linux/arm64; otras plataformas deben ser construidas y distribuidas por usted.

## Camino más corto (plataforma no oficial de construcción propia)

```bash
# 1) Build (choose a version; it must match the version in the request below)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# 2) Host on the panel host or a GitHub Release, then compute the checksum
sha256sum tervion-agent-linux-arm

# 3) Push through the panel API (see 3.5 for how to get TOKEN)
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'
```

Consulte la sección 3 para conocer las restricciones detalladas (lista de hosts permitidos, confirmación de versión, reversión).

---

## 1. Consulta la plataforma y los métodos disponibles

El Agent informa `GOOS` / `GOARCH` en su latido y el panel selecciona el paquete de actualización en función de esos valores. En el nodo, ejecute:

```bash
uname -s -m
```

El panel registra la plataforma que realmente utiliza al enviar una actualización:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Plataforma | Asset de lanzamiento oficial | Binario local del panel | URL personalizada | Reemplazo manual |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Otros linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (punto final de descarga restringido) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd y otros Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Por qué la distribución local del panel es limitada: el punto final del panel `/api/v1/agent/download` solo acepta `os=linux` con `arch=amd64|arm64` y solo sirve archivos ELF. Incluso si se coloca `tervion-agent-linux-arm` en el directorio, el punto final devuelve `400 unsupported os/arch`. Para otras plataformas, utilice el flujo personalizado URL en la sección 3 o el reemplazo manual en la sección 5.
>
> Actualmente, Agent tampoco se puede realizar una compilación cruzada para Windows (algunos códigos específicos de la plataforma no están adaptados), por lo que Windows está marcado como no compatible.

---

## 2. Método 1: actualización desde la interfaz de usuario del panel (linux/amd64, linux/arm64 oficial)

### 2.1 Requisitos previos

- El nodo está en línea en el panel.
- O:
 - el panel tiene un binario local Agent para la plataforma del nodo (ver sección 4); o
 - el panel puede acceder a las versiones de GitHub (o ha configurado un canal de trabajo en Configuración del sistema → Aceleración de GitHub).

### 2.2 Pasos

1. Abra Gestión de nodos y luego los detalles del nodo de destino.
2. En la tarjeta de actualización Agent, verifique la versión actual de Agent.
3. Elige una fuente:
 - Actualización desde el panel: utiliza el binario local del panel (la versión local del Panel se muestra al lado).
 - Actualización de GitHub: elija una versión (el panel resuelve el asset `tervion-agent-{os}-{arch}` para la plataforma del nodo).
4. Haga clic en actualizar. El Agent descarga el paquete, verifica SHA-256, realiza una copia de seguridad del binario actual como `<binary>.bak` y se reinicia.
5. Espere a que el Agent se vuelva a conectar. Los núcleos/proxies que ya se ejecutan en el nodo no se reciclan (la unidad systemd usa `KillMode=process`).
6. La versión actual de Agent cambia a la versión de destino cuando se completa la actualización.

### 2.3 Actualización por lotes

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: cada nodo resuelve el asset oficial para su propio sistema operativo/arch.
- `source=panel`: utiliza los binarios locales del panel.
- No pase `download_url` al punto final del lote: se utiliza un URL para cada nodo y solo se adapta a los clústeres donde todos los nodos comparten la misma plataforma.

---

## 3. Método 2: construya el Agent usted mismo y empújelo a través del panel (recomendado para otras plataformas)

El `update-agent` API del panel acepta un `download_url` + `checksum` explícito, por lo que cualquier plataforma que pueda construir y alojar se puede actualizar a través del panel.

### 3.1 Construir

Ejemplo para linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` coincide con la compilación Agent en el Makefile del repositorio.
- Para linux/arm64 utilice `GOARCH=arm64`; para linux/386 utilice `GOARCH=386`, etc.
- macOS: `GOOS=darwin GOARCH=arm64` (el Agent se compila, pero las funciones exclusivas del Linux, como firewall, limitación de velocidad y administración de núcleos, no están disponibles; su ejecución no está validada oficialmente).
- Debe controlar la cadena de versión: sin `-X ...Version=`, el binario informa la versión incrustada en el repositorio (consulte `internal/constants/version`). Agregue un sufijo para compilaciones personalizadas para evitar colisiones con la versión actual del nodo.

### 3.2 La versión debe coincidir con la solicitud del panel

El panel utiliza el `version` en la solicitud como versión de destino, luego confirma el éxito mediante la versión que informa el nuevo Agent después de volver a conectarse. Por lo tanto:

- La solicitud `version` debe ser igual al valor `version=` en el registro de inicio del nuevo binario:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Si la versión de destino es igual a la versión actual del nodo, el panel rechaza el envío: `server N already on version ...`.
- Para compilaciones personalizadas, use `-ldflags "-X ...Version=v1.1.2+custom.1"` y envíe `v1.1.2+custom.1` en la solicitud. Esto fuerza el empujón y permite que el panel lo confirme.

### 3.3 Alojar el binario (el nodo debe poder descargarlo, desde un host permitido)

El Agent solo descarga actualizaciones de:

- Los hosts propios del panel: `panel.host`, `panel.public_host`, `panel.grpc_host` (ver `/opt/tervion-agent/config.yaml` en el nodo).
- Direcciones de loopback (pruebas locales).
- Hosts GitHub (se requiere HTTPS): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Se rechaza cualquier otro host de terceros:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> No utilice un GitHub de aceleración URL (como `https://gh-proxy.com/https://github.com/...`) directamente como `download_url`: su host no está en la lista de permitidos. Utilice el `https://github.com/...` URL original; el Agent lo reescribe según sus propios ajustes de aceleración del GitHub.

Dos opciones de alojamiento comunes:

A. Versión GitHub (recomendada para nodos que pueden llegar a GitHub)

Cree una versión en cualquier repositorio público, cargue el binario y un archivo `.sha256` coincidente y use la descarga de assets URL (no la página de versión URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Mismo anfitrión que el panel

Entregue el archivo desde el mismo host que `panel.host` / `public_host` / `grpc_host` en la configuración Agent. Para una prueba rápida:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Descargar URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
El nombre de host debe coincidir exactamente con la configuración de Agent (una IP y un nombre de dominio no son intercambiables). Asegúrese de que el firewall del nodo permita el puerto.

### 3.4 Calcular la suma de comprobación

El Agent rechaza actualizaciones sin SHA-256. Calcúlelo (en macOS use `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Pasar `checksum` en la solicitud es la opción más sencilla. Si se omite, el Agent recupera el `<download_url>.sha256` (una cadena simple de 64 hexadecimales o una línea estilo `sha256sum` funcionan).

### 3.5 Llamar al panel API

```bash
TOKEN=$(curl -sS -X POST 'https://<panel-host>/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"<password>"}' | jq -r '.data.access_token')

curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "version": "v1.1.2+custom.1",
    "download_url": "https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm",
    "checksum": "<64-hex sha256>",
    "source": "custom"
  }'
```

Notas:

- Cuando se configura `download_url`, se requiere `version`; `source` es solo una etiqueta y no afecta la selección de assets.
- Cada plataforma tiene un URL diferente. Empuje un nodo a la vez; no utilice el punto final por lotes para paquetes específicos de la plataforma.
- Si el nodo tiene configurado `update.public_key`, el panel firma el checksum automáticamente. Los comandos gRPC elaborados a mano se rechazan porque la firma no se puede falsificar.

### 3.6 Ver el progreso

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Estados de tarea: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` está confirmado por la versión que informa Agent después de volver a conectarse.
- Las tareas del lado del panel expiran después de 40 minutos y permiten hasta 3 intentos (inicial + 2 reintentos).
- La versión actual Agent en la interfaz de usuario se actualiza después del latido; También puedes consultar la lista de nodos:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Método 3: directorio binario local del panel (solo linux/amd64, linux/arm64)

Adecuado para entornos de intranet/fuera de línea. Directorio:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Con la instalación predeterminada, el directorio de datos es `<install dir>/data`, por lo que suele ser:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Contenidos de ejemplo:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Reglas:

- Los nombres de los archivos deben ser `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` es el valor de `go env GOARCH`; `arm` no distingue armv6/v7).
- `VERSION` contiene la versión de destino y debe coincidir con la versión que informan los archivos binarios. Solo hay un archivo `VERSION` para todas las plataformas en el directorio.
- El directorio se vuelve a escanear cada vez que se presiona, por lo que no es necesario reiniciar el panel después de agregar o reemplazar archivos binarios.
- El panel calcula SHA-256 automáticamente; no es necesario que lo proporciones.
- Si la interfaz de usuario muestra Actualización desde el panel depende de si la propia plataforma del panel (linux/amd64) tiene un binario local. Para nodos en otras arquitecturas, el botón puede aparecer pero la descarga fallará; utilice la sección 3 en su lugar.
- Con `source=panel`, la versión de destino proviene del archivo `VERSION`; el `version` en la solicitud no lo anula.

Ejemplo de implementación (mantener modo de archivo `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Es posible que las instalaciones actualizadas desde versiones anteriores aún utilicen el directorio `corefusion-agent` y los nombres de archivo. El escáner del panel es compatible con el directorio heredado, pero `/api/v1/agent/download` solo sirve archivos de `tervion-agent`. Si una actualización local del panel devuelve 404, copie el binario en el directorio `tervion-agent` y actualice `VERSION`.

---

## 5. Método 4: reemplazo manual (cualquier plataforma, fuera de línea, panel no disponible)

Panel de bypass de sustitución manual pulsador. Es adecuado para trabajos únicos o sistemas que no son Linux. Primero haga una copia de seguridad del binario actual.

### 5.1 Linux (systemd, nueva instalación)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Las instalaciones anteriores pueden usar `/opt/corefusion-agent`, `corefusion-agent.service` y el binario `corefusion-agent`; consulte `systemctl cat corefusion-agent` para conocer las rutas reales.

### 5.2 Contenedores

El Agent normalmente no tiene ningún systemd dentro de un contenedor:

1. Localice la ruta binaria Agent montada en el contenedor.
2. Detener el contenedor.
3. Reemplace el binario y conserve un `.bak`.
4. Inicie el contenedor y verifique `version=` en los registros.

### 5.3 macOS / FreeBSD

Detenga, reemplace e inicie el proceso utilizando el administrador de procesos real (launchd, rc.d, supervisor,…). El Agent se basa en estas plataformas, pero las características del panel, como los núcleos de nodos, el firewall, la limitación de velocidad y las comprobaciones, dependen de las herramientas del Linux, y su ejecución no está validada oficialmente.

### 5.4 Confirmar después del reemplazo

Después de que el Agent se vuelve a conectar, se actualiza la versión actual del Agent del panel. El reemplazo manual no crea una tarea de actualización del lado del panel; esto es lo esperado.

---

## 6. Revertir

- Actualizaciones enviadas por el panel: el panel crea un `<binary>.bak` y escribe un marcador `.update-pending` antes de reemplazarlo. Si el nuevo binario comienza con una versión que no coincide con el marcador, Agent intenta retroceder desde `.bak`; Si el nuevo binario no puede iniciarse en absoluto, restaure `.bak` manualmente como se describe en la sección 5.
- Reemplazo manual: conserve su propio `.bak.<timestamp>`; detenga el servicio, restáurelo y comience de nuevo.
- El botón Revertir la interfaz de usuario del panel se aplica al binario del panel, no al Agent.

---

## 7. Solución de problemas

| Síntoma/error | causa | acción |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Uso del origen local del panel para un nodo que no es linux/amd64 o linux/arm64 | Utilice un URL personalizado (sección 3) o reemplazo manual (sección 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | No hay ningún archivo para esa plataforma en el directorio local del panel | Agregue un binario con el nombre correcto o use un URL personalizado |
| `release vX has no asset tervion-agent-linux-arm` | El comunicado oficial no tiene ningún asset para esa plataforma. | Constrúyalo usted mismo y utilice `download_url` |
| `refuse agent update from untrusted host` | El host de descarga no está en la lista de permitidos panel-host/GitHub | Utilice el host del panel o un GitHub Versión URL |
| `refuse agent update ... over http (https required)` | Los hosts GitHub deben usar HTTPS | Utilice un HTTPS URL |
| `checksum unavailable, refusing update` | No se proporciona ningún `checksum` y no se puede acceder al `<url>.sha256` | Pase `checksum` o aloje un `.sha256` coincidente |
| `version mismatch: expected X, got Y` | La solicitud `version` difiere de la versión que informa el binario | Alinearlos con `-ldflags -X ...Version=` o arreglar la solicitud |
| `server N already on version X` | La versión de destino es igual a la versión actual del nodo | Agregue un sufijo personalizado o confirme que la actualización es realmente necesaria |
| `update signature rejected` | El nodo tiene `update.public_key`, pero la firma del comando no es válida | Empujar a través del panel API; no hagas comandos a mano |
| `server N is offline, cannot push update` | El nodo no está en línea. | Restaure primero la conexión Agent |
| `server N already has an update in progress` | Se está ejecutando otra actualización para este nodo. | Espere a que termine o expire el tiempo (40 minutos en el lado del panel) |
| Agent nunca se vuelve a conectar después del reinicio | El binario no puede iniciarse, mala configuración, problema de puerto/certificado | Verifique `journalctl -u tervion-agent`; restaurar `.bak` y comenzar |

---

## 8. Referencia rápida

```bash
# Node platform
uname -s -m

# Build linux/armv7 (adjust the version as needed)
GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent

# Checksum
sha256sum tervion-agent-linux-arm

# Panel push
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/<node-id>/update-agent' \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2+custom.1","download_url":"https://.../tervion-agent-linux-arm","checksum":"<sha256>","source":"custom"}'

# Watch tasks
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN"

# Verify on the node
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```
