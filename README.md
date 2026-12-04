# Calculadora de Precificação

Aplicação desktop em Go e Wails v3.1.0, com HTML, CSS e JavaScript vanilla.
Nesta etapa, abre somente uma janela básica. O domínio de precificação já existe
em `internal/pricing`, mas ainda não está conectado à interface.

## Executar no Debian

Ambiente de referência: Debian 13 amd64, Go 1.26.11, Wails CLI v3.1.0,
GTK4 e WebKitGTK 6.0, com sessão gráfica ativa e CGO habilitado.
O mínimo declarado pelo módulo é Go 1.26.0. Use `wails3 doctor` para verificar
os pré-requisitos nativos. A CLI deve estar no PATH (normalmente `~/go/bin`).

```sh
go run .
```

Alternativamente, `wails3 task run` executa o mesmo comando pelo `Taskfile.yml`.
Não há recarga automática nesta estrutura mínima: após editar, feche e reabra.
Não são necessários npm, Vite ou downloads de recursos para a interface.
As dependências Go precisam estar disponíveis no cache antes de compilar offline.

## Compilar e validar

```sh
wails3 task build
./bin/calculadora-markup
go test ./...
go vet ./...
```

O build atual é local para desenvolvimento; empacotamento e distribuição Windows
serão tratados em outra etapa. Os arquivos HTML/CSS/JS são incorporados ao binário
pelo pacote `embed`, sem depender do diretório de frontend na execução.
As bibliotecas nativas do sistema continuam sendo necessárias.

## Estrutura atual

- `main.go`: cria a aplicação, disponibiliza os assets e abre a janela Wails.
- `frontend/`: página básica local; o JavaScript apenas indica que foi carregado.
- `internal/pricing/`: domínio e testes, independentes do Wails.
- `Taskfile.yml`: comandos mínimos de execução e build local do Wails v3.
- `go.mod` e `go.sum`: módulo original e dependências Go com versões/checksums.
- `AGENTS.md`: arquitetura, regras comerciais e fluxo incremental do projeto.

O Wails gerencia a janela, a WebView e o carregamento dos assets. Não há servidor
HTTP próprio, API REST ou serviços/bindings da calculadora nesta etapa.
`app.go` será introduzido quando a camada de aplicação for autorizada.
Wails v3 não utiliza o `wails.json` nem o diretório `wailsjs` do v2.
