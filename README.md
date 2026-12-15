# Sketchfab Ripper CLI (v1)

CLI em Go que automatiza o navegador (via `go-rod`) e injeta o userscript [sketchfab-ripper.user.js](sketchfab-ripper.user.js) para baixar modelos do Sketchfab em `.zip` (contendo `.glb` ou `.fbx` + texturas) direto pelo terminal.

---

## 1. Instalação e Compilação

### Opção A: Rodar direto da pasta `v1`
```bash
cd "/Applications/SERVER/🧩 EXTENSIONS/MODEL HUNTER/model-hunter-ripper-2/_ref-2/v1"
go build -o sketchfab-ripper .
./sketchfab-ripper -format glb -out ./downloads "https://sketchfab.com/3d-models/..."
```

### Opção B: Instalar globalmente com `go install .`
> **Nota:** `go install .` usa o nome da pasta atual (`v1`) como nome do binário em `$(go env GOPATH)/bin/v1`. Se preferir o comando `sketchfab-ripper` globalmente, copie o binário compilado para `/usr/local/bin`:
```bash
go build -o sketchfab-ripper .
sudo mv sketchfab-ripper /usr/local/bin/
```
Ou, se usar `go install .`, garanta que o `PATH` do Go está no seu `~/.zshrc`:
```bash
echo 'export PATH="$PATH:$(go env GOPATH)/bin"' >> ~/.zshrc
source ~/.zshrc
```
Depois disso, você pode rodar `v1 ...` (ou `sketchfab-ripper ...` se moveu para `/usr/local/bin`) de qualquer pasta.

---

## 2. Como Usar

```bash
sketchfab-ripper [flags] <url-do-modelo>
```

### Flags disponíveis

| Flag | Padrão | Descrição |
| :--- | :--- | :--- |
| `-format` | `glb` | Formato de exportação: `glb` ou `fbx` (FBX binário 7.4). |
| `-out` | `.` | Pasta de destino onde o arquivo `.zip` será salvo (criada automaticamente se não existir). |
| `-headless` | `true` | Executa o Chromium em segundo plano (`true`) ou visível na tela (`false`). |
| `-timeout` | `2m0s` | Tempo máximo de espera para carregar o modelo e concluir o download (ex: `5m`). |
| `-rod` | `""` | Opções avançadas do `go-rod` (ex: caminho customizado do Chrome). |

### Exemplos

**Baixar em GLB para a pasta `./downloads`:**
```bash
./sketchfab-ripper -format glb -out ./downloads "https://sketchfab.com/3d-models/poly-survival-pack-b17e5d4b03704e37bfdd466bf046dea9"
```

**Baixar em FBX abrindo o navegador visível (útil para debugar):**
```bash
./sketchfab-ripper -format fbx -headless=false -out ./downloads "https://sketchfab.com/3d-models/..."
```

**Modelo muito pesado (aumentando o timeout para 5 minutos):**
```bash
./sketchfab-ripper -timeout 5m -out ./downloads "https://sketchfab.com/3d-models/..."
```

---

## 3. Troubleshooting

### `zsh: command not found: sketchfab-ripper`
- No `zsh`, o diretório atual não faz parte do `PATH`. Se estiver dentro da pasta `v1`, use `./sketchfab-ripper ...`.
- Se usou `go install .`, verifique se `$(go env GOPATH)/bin` está no seu `PATH` (`echo $PATH`) e lembre-se que `go install .` na pasta `v1` gera o binário com o nome `v1`.

### Timeout esperando o botão `GLB` ou `FBX`
- Modelos grandes demoram para carregar no viewer WebGL. Aumente o tempo com `-timeout 5m`.
- Rode com `-headless=false` para ver se a página pediu login, exibiu captcha ou se o modelo falhou ao carregar.

### Erro ao iniciar o navegador (`launch browser`)
- Na primeira execução, o `go-rod` baixa o Chromium automaticamente. Verifique sua conexão com a internet.
- Se já tiver o Google Chrome instalado no Mac, você pode apontar para ele via flag `-rod`:
  ```bash
  ./sketchfab-ripper -rod="bin=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" "https://sketchfab.com/3d-models/..."
  ```

### Animações perdendo frames
- O navegador pode reduzir a taxa de quadros em modo headless ou segundo plano. Use `-headless=false` para gravações de animação mais estáveis.
