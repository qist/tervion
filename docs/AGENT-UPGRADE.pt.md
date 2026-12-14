<!-- source: AGENT-UPGRADE.md | locale: pt | updated: 2026-12-14 -->
# Guia de atualização TERVION Agent

> Idiomas: [简体中文](AGENT-UPGRADE.md) · [English](AGENT-UPGRADE.en.md) · [繁體中文](AGENT-UPGRADE.zh-TW.md) · [Русский](AGENT-UPGRADE.ru.md) · [日本語](AGENT-UPGRADE.ja.md) · [한국어](AGENT-UPGRADE.ko.md) · [Deutsch](AGENT-UPGRADE.de.md) · [Français](AGENT-UPGRADE.fr.md) · [Español](AGENT-UPGRADE.es.md) · Português · [Türkçe](AGENT-UPGRADE.tr.md) · [Bahasa Indonesia](AGENT-UPGRADE.id.md) · [ไทย](AGENT-UPGRADE.th.md) · [Tiếng Việt](AGENT-UPGRADE.vi.md) · [العربية](AGENT-UPGRADE.ar.md) · [فارسی](AGENT-UPGRADE.fa.md)

> Este guia é para operadores que atualizam o Agent através do painel. Ele se concentra em plataformas diferentes de linux/amd64 e linux/arm64 e na construção do Agent você mesmo. Os lançamentos oficiais enviam apenas binários linux/amd64 e linux/arm64; outras plataformas devem ser construídas e distribuídas por você.

## Caminho mais curto (plataforma autoconstruída e não oficial)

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

Consulte a seção 3 para ver as restrições detalhadas (lista de permissões de host, confirmação de versão, reversão).

---

## 1. Verifique a plataforma e os métodos disponíveis

O Agent reporta `GOOS`/`GOARCH` em sua pulsação e o painel seleciona o pacote de atualização com base nesses valores. No nó, execute:

```bash
uname -s -m
```

O painel registra a plataforma que ele realmente usa ao enviar uma atualização:

```text
[AgentUpdater] update pushed to server 2 (attempt 1/3): v1.1.1 → v1.1.2 (platform=linux-amd64)
```

| Plataforma | Recurso de lançamento oficial | Binário local do painel | URL personalizada | Substituição manual |
|----------|------------------------|--------------------|------------|--------------------|
| linux/amd64 | ✅ | ✅ | ✅ | ✅ |
| linux/arm64 | ✅ | ✅ | ✅ | ✅ |
| Outros linux GOARCH (arm, 386, riscv64, loong64, ppc64le, s390x, …) | ❌ | ❌ (ponto final de download restrito) | ✅ | ✅ |
| darwin/amd64, darwin/arm64 | ❌ | ❌ | ✅ | ✅ |
| freebsd e outros Unix | ❌ | ❌ | ✅ | ✅ |
| windows | ❌ | ❌ | ❌ | ❌ |

> Por que a distribuição local do painel é limitada: o endpoint do painel `/api/v1/agent/download` aceita apenas `os=linux` com `arch=amd64|arm64` e serve apenas arquivos ELF. Mesmo que `tervion-agent-linux-arm` seja colocado no diretório, o terminal retornará `400 unsupported os/arch`. Para outras plataformas, use o fluxo URL personalizada na seção 3 ou a substituição manual na seção 5.
>
> Atualmente, o Agent também não pode ser compilado cruzado para Windows (alguns códigos específicos da plataforma não são adaptados), portanto, Windows está marcado como não suportado.

---

## 2. Método 1: atualização da IU do painel (linux/amd64, linux/arm64 oficial)

### 2.1 Pré-requisitos

- O nó está online no painel.
- Ou:
 - o painel possui um binário local Agent para a plataforma do nó (ver seção 4); ou
 - o painel pode alcançar as versões GitHub (ou você configurou um canal funcional em Configurações do sistema → Aceleração GitHub).

### 2.2 Passos

1. Abra Node Management e depois os detalhes do nó de destino.
2. No cartão de atualização Agent, verifique a versão atual do Agent.
3. Escolha uma fonte:
 - Atualização do painel: usa o binário local do painel (a versão local do painel é mostrada ao lado).
 - Atualização de GitHub: escolha uma versão (o painel resolve o asset `tervion-agent-{os}-{arch}` para a plataforma do nó).
4. Clique em atualizar. O Agent baixa o pacote, verifica o SHA-256, faz backup do binário atual como `<binary>.bak` e se reinicia.
5. Aguarde o Agent se reconectar. Núcleos/proxies já em execução no nó não são reciclados (a unidade systemd usa `KillMode=process`).
6. A versão atual do Agent muda para a versão de destino quando a atualização é concluída.

### 2.3 Atualização em lote

```bash
curl -sS -X POST 'https://<panel-host>/api/v1/node-servers/update-all-agents' \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"version":"v1.1.2","source":"github"}'
```

- `source=github`: cada nó resolve o asset oficial para seu próprio sistema operacional/arch.
- `source=panel`: usa os binários locais do painel.
- Não passe `download_url` para o terminal em lote: um URL é usado para cada nó e cabe apenas em clusters onde todos os nós compartilham a mesma plataforma.

---

## 3. Método 2: construa você mesmo o Agent e empurre-o através do painel (recomendado para outras plataformas)

O `update-agent` API do painel aceita um `download_url` + `checksum` explícito, portanto, qualquer plataforma que você possa construir e hospedar pode ser atualizada por meio do painel.

### 3.1 Construir

Exemplo para linux/arm (armv7):

```bash
git clone https://github.com/qist/tervion.git
cd tervion

GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
  go build -tags agent -trimpath \
  -ldflags "-s -w -X github.com/qist/tervion/internal/constants.Version=v1.1.2+custom.1" \
  -o tervion-agent-linux-arm ./cmd/agent
```

- `-tags agent` corresponde à compilação Agent no repositório Makefile.
- Para linux/arm64 use `GOARCH=arm64`; para linux/386 use `GOARCH=386` e assim por diante.
- macOS: `GOOS=darwin GOARCH=arm64` (o Agent é compilado, mas recursos exclusivos do Linux, como firewall, limitação de taxa e gerenciamento de núcleo, não estão disponíveis; sua execução não é oficialmente validada).
- Você deve controlar a string da versão: sem `-X ...Version=`, o binário reporta a versão incorporada no repositório (consulte `internal/constants/version`). Adicione um sufixo para compilações personalizadas para evitar colidir com a versão atual do nó.

### 3.2 A versão deve corresponder à solicitação do painel

O painel usa o `version` na solicitação como a versão de destino e, em seguida, confirma o sucesso pela versão que o novo Agent relata após a reconexão. Portanto:

- A solicitação `version` deve ser igual ao valor `version=` no log de inicialização do novo binário:

  ```bash
  journalctl -u tervion-agent -n 50 --no-pager | grep 'version='
  ```

- Se a versão de destino for igual à versão atual do nó, o painel recusará o push: `server N already on version ...`.
- Para compilações personalizadas, use `-ldflags "-X ...Version=v1.1.2+custom.1"` e envie `v1.1.2+custom.1` na solicitação. Isso força o empurrão e permite que o painel o confirme.

### 3.3 Hospedar o binário (o nó deve ser capaz de baixá-lo, de um host permitido)

O Agent baixa atualizações apenas de:

- Os próprios hosts do painel: `panel.host`, `panel.public_host`, `panel.grpc_host` (veja `/opt/tervion-agent/config.yaml` no nó).
- Endereços de loopback (teste local).
- Hosts GitHub (HTTPS necessário): `github.com`, `api.github.com`, `objects.githubusercontent.com`, `raw.githubusercontent.com`, `codeload.github.com`, `release-assets.githubusercontent.com`.

Qualquer outro host de terceiros é rejeitado:

```text
refuse agent update from untrusted host "dl.example.com" (allowed: panel hosts and GitHub release hosts)
```

> Não use uma aceleração GitHub URL (como `https://gh-proxy.com/https://github.com/...`) diretamente como `download_url`: seu host não está na lista de permissões. Use o `https://github.com/...` URL original; o Agent o reescreve de acordo com suas próprias configurações de aceleração GitHub.

Duas opções de hospedagem comuns:

A. Versão GitHub (recomendado para nós que podem atingir GitHub)

Crie uma versão em qualquer repositório público, carregue o binário e um arquivo `.sha256` correspondente e use o download de assets URL (não a página de versão URL):

```text
https://github.com/<owner>/<repo>/releases/download/<tag>/tervion-agent-linux-arm
```

B. Mesmo host do painel

Sirva o arquivo do mesmo host que `panel.host`/`public_host`/`grpc_host` na configuração Agent. Para um teste rápido:

```bash
mkdir -p /srv/agent-dist && cd /srv/agent-dist
python3 -m http.server 18080 --bind 0.0.0.0
```

Baixe URL: `http://<panel-host>:18080/tervion-agent-linux-arm`.
O nome do host deve corresponder exatamente à configuração Agent (um IP e um nome de domínio não são intercambiáveis). Certifique-se de que o firewall do nó permita a porta.

### 3.4 Calcular a soma de verificação

O Agent recusa atualizações sem SHA-256. Calcule (em macOS use `shasum -a 256`):

```bash
sha256sum tervion-agent-linux-arm | awk '{print $1}'
```

Passar `checksum` na solicitação é a opção mais simples. Se omitido, Agent busca `<download_url>.sha256` (uma string simples de 64 hexadecimais ou uma linha no estilo `sha256sum` funcionam).

### 3.5 Ligue para o painel API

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

- Quando `download_url` é definido, `version` é necessário; `source` é apenas um rótulo e não afeta a seleção de assets.
- Cada plataforma possui um URL diferente. Envie um nó por push; não use o endpoint em lote para pacotes específicos da plataforma.
- Se o nó tiver `update.public_key` configurado, o painel assina a soma de verificação automaticamente. Comandos gRPC feitos à mão são rejeitados porque a assinatura não pode ser falsificada.

### 3.6 Observe o progresso

```bash
curl -sS 'https://<panel-host>/api/v1/node-servers/pending-agent-updates' \
  -H "Authorization: Bearer $TOKEN" | jq
```

Estados da tarefa: `pending` → `downloading` → `verifying` → `replacing` → `restarting` → `done` / `failed`.

- `done` é confirmado pela versão relatada pelo Agent após a reconexão.
- As tarefas no painel expiram após 40 minutos e permitem até 3 tentativas (inicial + 2 tentativas).
- A versão atual do Agent na UI é atualizada após a pulsação; você também pode consultar a lista de nós:

  ```bash
  curl -sS 'https://<panel-host>/api/v1/node-servers' \
    -H "Authorization: Bearer $TOKEN" \
    | jq '.data.items[] | {id,name,agent_status,agent_version}'
  ```

---

## 4. Método 3: diretório binário local do painel (somente linux/amd64, linux/arm64)

Adequado para ambientes intranet/offline. Diretório:

```text
<panel data dir>/binaries/active/tervion-agent/
```

Com a instalação padrão, o diretório de dados é `<install dir>/data`, então geralmente é:

```text
/opt/tervion/data/binaries/active/tervion-agent/
```

Conteúdo de exemplo:

```text
VERSION
tervion-agent-linux-amd64
tervion-agent-linux-arm64
```

Regras:

- Os nomes dos arquivos devem ser `tervion-agent-{GOOS}-{GOARCH}` (`GOARCH` é o valor de `go env GOARCH`; `arm` não distingue armv6/v7).
- `VERSION` contém a versão de destino e deve corresponder à versão relatada pelos binários. Existe apenas um arquivo `VERSION` para todas as plataformas no diretório.
- O diretório é verificado novamente a cada push, portanto, nenhuma reinicialização do painel é necessária após adicionar ou substituir binários.
- O painel calcula SHA-256 automaticamente; você não precisa fornecê-lo.
- Se a UI mostra Atualização do painel depende se a própria plataforma do painel (linux/amd64) tem um binário local. Para nós em outras arquiteturas o botão pode aparecer mas o download falhará; use a seção 3.
- Com `source=panel`, a versão de destino vem do arquivo `VERSION`; o `version` na solicitação não o substitui.

Exemplo de implantação (manter modo de arquivo `0755`):

```bash
scp tervion-agent-linux-arm64 root@<panel-host>:/opt/tervion/data/binaries/active/tervion-agent/
ssh root@<panel-host> 'printf "v1.1.2\n" > /opt/tervion/data/binaries/active/tervion-agent/VERSION'  # use the binary's actual version
```

Instalações atualizadas de versões mais antigas ainda podem usar o diretório `corefusion-agent` e nomes de arquivo. O scanner do painel é compatível com o diretório legado, mas `/api/v1/agent/download` serve apenas arquivos de `tervion-agent`. Se uma atualização do painel local retornar 404, copie o binário no diretório `tervion-agent` e atualize `VERSION`.

---

## 5. Método 4: substituição manual (qualquer plataforma, offline, painel indisponível)

A substituição manual ignora o impulso do painel. É adequado para trabalhos únicos ou sistemas não Linux. Faça backup do binário atual primeiro.

### 5.1 Linux (systemd, nova instalação)

```bash
systemctl stop tervion-agent

cp -a /opt/tervion-agent/tervion-agent \
      /opt/tervion-agent/tervion-agent.bak.$(date +%Y%m%d%H%M%S)

install -m 0755 tervion-agent-linux-arm /opt/tervion-agent/tervion-agent
systemctl start tervion-agent

systemctl status tervion-agent --no-pager
journalctl -u tervion-agent -n 80 --no-pager | grep 'version='
```

Instalações mais antigas podem usar `/opt/corefusion-agent`, `corefusion-agent.service` e o binário `corefusion-agent`; verifique `systemctl cat corefusion-agent` para os caminhos reais.

### 5.2 Recipientes

O Agent geralmente não possui systemd dentro de um contêiner:

1. Localize o caminho binário Agent montado no contêiner.
2. Pare o contêiner.
3. Substitua o binário e mantenha um `.bak`.
4. Inicie o contêiner e verifique `version=` nos logs.

### 5.3 macOS/FreeBSD

Pare, substitua e inicie o processo usando o gerenciador de processos real (launchd, rc.d, supervisor,…). O Agent se baseia nessas plataformas, mas os recursos do painel, como núcleos de nós, firewall, limitação de taxa e verificações, dependem das ferramentas do Linux, e sua execução não é oficialmente validada.

### 5.4 Confirmação após substituição

Depois que o Agent for reconectado, a versão atual do Agent do painel será atualizada. A substituição manual não cria uma tarefa de atualização no painel; isso é esperado.

---

## 6. Reverter

- Atualizações enviadas pelo painel: o painel cria um `<binary>.bak` e grava um marcador `.update-pending` antes de substituir. Se o novo binário começar com uma versão que não corresponda ao marcador, o Agent tentará reverter de `.bak`; se o novo binário não puder ser iniciado, restaure `.bak` manualmente conforme descrito na seção 5.
- Substituição manual: mantenha seu próprio `.bak.<timestamp>`; interrompa o serviço, restaure-o e comece novamente.
- O botão Rollback da UI do painel se aplica ao binário do painel, não ao Agent.

---

## 7. Solução de problemas

| Sintoma/erro | Causa | Ação |
|-----------------|-------|--------|
| `400 unsupported os/arch` | Usando a origem local do painel para um nó que não é linux/amd64 ou linux/arm64 | Use um URL personalizada (seção 3) ou substituição manual (seção 5) |
| `no agent binary for platform linux-arm (available: [linux-amd64])` | Nenhum arquivo para essa plataforma no diretório local do painel | Adicione um binário nomeado corretamente ou use um URL personalizada |
| `release vX has no asset tervion-agent-linux-arm` | O lançamento oficial não tem nenhum asset para essa plataforma | Construa você mesmo e use `download_url` |
| `refuse agent update from untrusted host` | O host de download não está na lista de permissões panel-host/GitHub | Use o host do painel ou uma versão GitHub URL |
| `refuse agent update ... over http (https required)` | Os hosts GitHub devem usar HTTPS | Use um HTTPS URL |
| `checksum unavailable, refusing update` | Nenhum `checksum` fornecido e `<url>.sha256` está inacessível | Passe `checksum` ou hospede um `.sha256` correspondente |
| `version mismatch: expected X, got Y` | A solicitação `version` difere da versão relatada pelo binário | Alinhe-os com `-ldflags -X ...Version=` ou corrija a solicitação |
| `server N already on version X` | A versão de destino é igual à versão atual do nó | Adicione um sufixo personalizado ou confirme se a atualização é realmente necessária |
| `update signature rejected` | O nó possui `update.public_key`, mas a assinatura do comando é inválida | Empurre o painel API; não crie comandos manualmente |
| `server N is offline, cannot push update` | O nó não está online | Restaure a conexão Agent primeiro |
| `server N already has an update in progress` | Outra atualização está em execução para este nó | Aguarde a conclusão ou o tempo limite (40 minutos no lado do painel) |
| Agent nunca se reconecta após reiniciar | O binário não pode ser iniciado, configuração incorreta, problema de porta/certificado | Verifique `journalctl -u tervion-agent`; restaure `.bak` e inicie |

---

## 8. Referência rápida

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
